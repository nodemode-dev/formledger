package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/crypt"
	"github.com/nodemode-ai/formledger/internal/cryptvfs"
)

func Encrypt(ctx context.Context, dataDir, keyFile string) (string, error) {
	path := crypt.KeyPath(keyFile)
	if path == "" {
		return "", errors.New("set FORMLEDGER_KEY_FILE to the key (formledger keygen makes one, keep it outside the data directory)")
	}
	key, err := crypt.ReadKey(path)
	if err != nil {
		return "", err
	}
	if crypt.Encrypted(dataDir) {
		_, err := crypt.Load(dataDir, path, true)
		return "", err
	}
	if !HasData(dataDir) {
		return "", errors.New("there is no ledger to encrypt; start FormLedger with FORMLEDGER_KEY_FILE set and it is encrypted from the first write")
	}
	if sealed, err := Sealed(dataDir); err != nil {
		return "", err
	} else if sealed {
		return "", Remark(dataDir, key)
	}

	dbPath := filepath.Join(dataDir, FileName)
	encPath := dbPath + ".encrypting"
	os.Remove(encPath)
	plain, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return "", err
	}
	if _, err := plain.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		plain.Close()
		return "", err
	}
	copyPath := plainCopyName(dataDir, time.Now())
	if _, err := plain.ExecContext(ctx, "VACUUM INTO "+sqlString(copyPath)); err != nil {
		plain.Close()
		os.Remove(copyPath)
		return "", fmt.Errorf("keeping a plain copy: %w", err)
	}
	os.Chmod(copyPath, 0o600)
	if err := Register(key); err != nil {
		plain.Close()
		os.Remove(copyPath)
		return "", err
	}
	_, err = plain.ExecContext(ctx, "VACUUM INTO "+sqlString(sealedURI(encPath)))
	plain.Close()
	if err != nil {
		os.Remove(encPath)
		os.Remove(copyPath)
		return "", fmt.Errorf("encrypting the database: %w", err)
	}
	enc, err := sql.Open("sqlite", sealedURI(encPath))
	if err != nil {
		os.Remove(copyPath)
		return "", err
	}
	var check string
	err = enc.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&check)
	enc.Close()
	if err != nil || check != "ok" {
		os.Remove(encPath)
		os.Remove(copyPath)
		return "", fmt.Errorf("the encrypted copy failed its check: %v %s", err, check)
	}
	if err := os.Chmod(encPath, 0o600); err != nil {
		return "", err
	}
	for _, path := range []string{copyPath, encPath} {
		if err := syncFile(path); err != nil {
			return "", err
		}
	}
	if err := os.Rename(encPath, dbPath); err != nil {
		return "", err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		os.Remove(dbPath + suffix)
	}
	return copyPath, key.WriteMeta(dataDir)
}

var uriSafe = strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23")

func sealedURI(path string) string { return "file:" + uriSafe.Replace(path) + "?vfs=" + VFSName }

func syncFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	err = f.Sync()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func firstPage(dataDir string) ([]byte, error) {
	f, err := os.Open(filepath.Join(dataDir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	page := make([]byte, cryptvfs.PageSize)
	n, err := io.ReadFull(f, page)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		err = nil
	}
	return page[:n], err
}

func Sealed(dataDir string) (bool, error) {
	page, err := firstPage(dataDir)
	return len(page) == cryptvfs.PageSize && !cryptvfs.Plain(page), err
}

func Remark(dataDir string, key *crypt.Key) error {
	page, err := firstPage(dataDir)
	if err != nil {
		return err
	}
	if len(page) != cryptvfs.PageSize || !cryptvfs.Opens(key.Sub("db", 64), page) {
		return fmt.Errorf("%w: %s is encrypted with another key, or it is damaged; nothing was changed", crypt.ErrWrongKey, FileName)
	}
	return key.WriteMeta(dataDir)
}

const PlainCopyNote = "This copy is NOT encrypted: anyone who can read the file can read your books. Delete it or move it somewhere safe once you are sure the encrypted ledger opens."

func plainCopyName(dataDir string, now time.Time) string {
	base := filepath.Join(dataDir, "formledger-plain-copy-"+now.Format("2006-01-02"))
	p := base + ".db"
	for n := 2; ; n++ {
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			return p
		}
		p = fmt.Sprintf("%s-%d.db", base, n)
	}
}

func sqlString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
