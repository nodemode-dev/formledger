package dock

import (
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"runtime"
	"strings"

	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

var (
	errLocal   = httpx.Fail(http.StatusForbidden, "dock_local_only", "the terminals answer only the FormLedger window on this computer")
	errOwner   = httpx.Fail(http.StatusForbidden, "dock_owner_only", "only the owner of these books may open terminals")
	errAndroid = httpx.Fail(http.StatusNotImplemented, "dock_android", "terminals are not available on Android; agents run in Termux, from the dock's Termux agents tab")
)

var proxyHeaders = []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip"}

func loopbackName(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}
	a, err := netip.ParseAddr(host)
	return err == nil && a.Unmap().IsLoopback()
}

func local(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	peer, err := netip.ParseAddr(host)
	if err != nil || !peer.Unmap().IsLoopback() {
		return false
	}
	for _, h := range proxyHeaders {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	if !loopbackName(r.Host) {
		return false
	}
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !strings.EqualFold(u.Host, r.Host) {
			return false
		}
	}
	return r.Header.Get("Sec-Fetch-Site") != "cross-site"
}

func guard(a *auth.Service, h auth.PrincipalHandler) http.HandlerFunc {
	return a.Session(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if runtime.GOOS == "android" {
			return errAndroid
		}
		if !local(r) {
			return errLocal
		}
		if p.Role != policy.Owner {
			return errOwner
		}
		return h(w, r, p)
	})
}
