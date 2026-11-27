package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nodemode-ai/formledger/internal/crypt"
)

func Encrypt(ctx context.Context, dataDir, keyFile string) error {
	path := crypt.KeyPath(keyFile)
	if path == "" {
		return errors.New("set FORMLEDGER_KEY_FILE to the key (formledger keygen makes one, keep it outside the data directory)")
	}
	key, err := crypt.ReadKey(path)
	if err != nil {
		return err
	}
	if crypt.Encrypted(dataDir) {
		_, err := crypt.Load(dataDir, path, true)
		return err
	}
	if !HasData(dataDir) {
		return errors.New("there is no ledger to encrypt; start FormLedger with FORMLEDGER_KEY_FILE set and it is encrypted from the first write")
	}

	dbPath := filepath.Join(dataDir, FileName)
	encPath := dbPath + ".encrypting"
	os.Remove(encPath)
	plain, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	if _, err := plain.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		plain.Close()
		return err
	}
	if err := Register(key); err != nil {
		plain.Close()
		return err
	}
	_, err = plain.ExecContext(ctx, "VACUUM INTO "+sqlString("file:"+encPath+"?vfs="+VFSName))
	plain.Close()
	if err != nil {
		os.Remove(encPath)
		return fmt.Errorf("encrypting the database: %w", err)
	}
	enc, err := sql.Open("sqlite", "file:"+encPath+"?vfs="+VFSName)
	if err != nil {
		return err
	}
	var check string
	err = enc.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&check)
	enc.Close()
	if err != nil || check != "ok" {
		os.Remove(encPath)
		return fmt.Errorf("the encrypted copy failed its check: %v %s", err, check)
	}
	if err := os.Chmod(encPath, 0o600); err != nil {
		return err
	}
	if err := os.Rename(encPath, dbPath); err != nil {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		os.Remove(dbPath + suffix)
	}
	return key.WriteMeta(dataDir)
}

func sqlString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
