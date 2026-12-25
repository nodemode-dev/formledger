package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/nodemode-ai/formledger/internal/config"
	"github.com/nodemode-ai/formledger/internal/crypt"
	"github.com/nodemode-ai/formledger/internal/formsecrets"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	appID          = "formledger"
	ledgerKeyName  = "ledger-database-key"
	errNoPipedKey  = "the app gave no data key on standard input; the server was not started"
	errBadPipedKey = "the data key on standard input is not a 32-byte key; the server was not started"
)

func openKeys(cfg config.Config, stdin *bufio.Reader) (*formsecrets.Store, error) {
	if !cfg.KeyPipe {
		return formsecrets.New(appID, cfg.DataDir, nil, "")
	}
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return nil, errors.New(errNoPipedKey)
	}
	key, err := hex.DecodeString(strings.TrimSpace(line))
	if err != nil || len(key) != 32 {
		return nil, errors.New(errBadPipedKey)
	}
	defer clear(key)
	return formsecrets.New(appID, cfg.DataDir, key, "")
}

func androidLedgerKey(keys *formsecrets.Store, dataDir string) (*crypt.Key, error) {
	hasData := store.HasData(dataDir)
	saved, ok, err := keys.Get(ledgerKeyName)
	if err != nil {
		return nil, err
	}
	if !ok {
		if crypt.Encrypted(dataDir) || hasData {
			return nil, errors.New("the ledger on this device is there but its key is not in the key store; nothing was replaced and the server was not started")
		}
		saved = crypt.Generate()
		if err := keys.Set(ledgerKeyName, saved); err != nil {
			return nil, err
		}
	}
	k, err := crypt.Parse([]byte(saved))
	if err != nil {
		return nil, err
	}
	if !crypt.Encrypted(dataDir) {
		sealed, err := store.Sealed(dataDir)
		if err == nil && sealed {
			err = store.Remark(dataDir, k)
		}
		if err != nil {
			return nil, err
		}
	}
	return crypt.Use(dataDir, k, hasData)
}
