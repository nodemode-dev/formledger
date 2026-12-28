package crypt

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

const HomeKeyName = "formledger.key"

var ErrKeyMissing = errors.New("the key of these books is missing")

func EnsureHome(dir string, inUse bool) (string, bool, error) {
	path := filepath.Join(dir, HomeKeyName)
	if _, err := os.Stat(path); err == nil {
		return path, false, nil
	} else if inUse && errors.Is(err, os.ErrNotExist) {
		return path, false, ErrKeyMissing
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", false, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return path, false, nil
	}
	if err != nil {
		return "", false, err
	}
	_, err = f.WriteString(Generate() + "\n")
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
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

const HomeBackedUpName = "formledger.key.backed-up"

type HomeState struct {
	Encrypted bool   `json:"encrypted"`
	MadeHere  bool   `json:"madeHere"`
	Path      string `json:"path,omitempty"`
	BackedUp  bool   `json:"backedUp"`
}

func HomeStatus(dataDir, keyFile, keyHome string) HomeState {
	st := HomeState{Encrypted: Encrypted(dataDir)}
	if configured := KeyPath(keyFile); configured != "" {
		st.Path = configured
		st.BackedUp = true
		return st
	}
	if keyHome == "" {
		return st
	}
	path := filepath.Join(keyHome, HomeKeyName)
	if _, err := os.Stat(path); err != nil {
		return st
	}
	st.MadeHere, st.Path = true, path
	_, err := os.Stat(filepath.Join(keyHome, HomeBackedUpName))
	st.BackedUp = err == nil
	return st
}

func ConfirmHomeBackup(keyHome string) error {
	if keyHome == "" {
		return errors.New("this ledger has no key made by FormLedger")
	}
	if _, err := os.Stat(filepath.Join(keyHome, HomeKeyName)); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(keyHome, HomeBackedUpName), []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o600)
}

const LossWarning = "Losing the key loses the books: without it nobody can read this ledger, not even you. Back the key file up now to a password manager or an offline drive."
