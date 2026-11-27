package app

import (
	"errors"
	"net"
	"net/http"
	"path/filepath"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

func acmeManager(d *Deps) *autocert.Manager {
	return &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(d.Config.ACMEDomains...),
		Cache:      autocert.DirCache(filepath.Join(d.Config.DataDir, "acme")),
		Email:      d.Config.ACMEEmail,
		Client:     &acme.Client{DirectoryURL: d.Config.ACMEDirectory},
	}
}

func serveChallenges(d *Deps, m *autocert.Manager) (*http.Server, error) {
	ln, err := net.Listen("tcp", d.Config.HTTPAddr)
	if err != nil {
		return nil, err
	}
	hs := &http.Server{Handler: m.HTTPHandler(nil), ReadHeaderTimeout: readHeaderTimeout}
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			d.Log.Warn("acme http listener", "err", err)
		}
	}()
	d.Log.Info("acme http listener", "addr", ln.Addr().String(), "domains", d.Config.ACMEDomains)
	return hs, nil
}
