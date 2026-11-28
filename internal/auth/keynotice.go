package auth

import (
	"net/http"

	"github.com/nodemode-ai/formledger/internal/config"
	"github.com/nodemode-ai/formledger/internal/crypt"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

func keyState() *crypt.HomeState {
	cfg, err := config.Load()
	if err != nil {
		return nil
	}
	st := crypt.HomeStatus(cfg.DataDir, cfg.KeyFile, cfg.KeyHome)
	return &st
}

func (s *Service) handleKeyBackedUp(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	if p.Role != policy.Owner {
		return httpx.Fail(http.StatusForbidden, "owner_only", "only the owner can confirm the key backup")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if crypt.KeyPath(cfg.KeyFile) != "" {
		return httpx.Fail(http.StatusConflict, "own_key", "this ledger uses a key file you gave it")
	}
	if err := crypt.ConfirmHomeBackup(cfg.KeyHome); err != nil {
		return httpx.Fail(http.StatusConflict, "no_home_key", "this ledger has no key made by FormLedger")
	}
	s.log.Info("the owner confirmed the key is backed up", "user", p.UserID)
	return s.handleMe(w, r, p)
}
