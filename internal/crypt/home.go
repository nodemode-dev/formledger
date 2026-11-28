package crypt

import (
	"errors"
	"os"
	"path/filepath"
)

const HomeKeyName = "formledger.key"

func EnsureHome(dir string) (string, bool, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", false, err
	}
	path := filepath.Join(dir, HomeKeyName)
	if _, err := os.Stat(path); err == nil {
		return path, false, nil
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return path, false, nil
	}
	if err != nil {
		return "", false, err
	}
	if _, err := f.WriteString(Generate() + "\n"); err != nil {
		f.Close()
		os.Remove(path)
		return "", false, err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return "", false, err
	}
	return path, true, nil
}

const LossWarning = "Losing the key loses the books: without it nobody can read this ledger, not even you. Back the key file up now to a password manager or an offline drive."
