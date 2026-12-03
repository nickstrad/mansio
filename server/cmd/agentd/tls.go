package main

import (
	"crypto/tls"
	"net"

	"github.com/nickstrad/mansio/server/internal/errs"
	"github.com/nickstrad/mansio/server/internal/tlsx"
)

// TLSFiles is the query listener's server certificate and key (PEM). With it the listener speaks HTTPS, h2 and
// http/1.1 by ALPN (protocols then does not apply).
type TLSFiles = tlsx.Files

// queryTLS loads the query listener's TLS config; nil without a tls section.
func (c *Config) queryTLS() (*tls.Config, error) {
	if c.TLS == nil {
		return nil, nil
	}
	t, err := tlsx.ServerConfig(c.TLS.CertFile, c.TLS.KeyFile)
	if err != nil {
		return nil, errs.Wrap(module, err, "cannot load the tls certificate").With("cert_file", c.TLS.CertFile)
	}
	return t, nil
}

// checkTLS requires TLS for a query listener off loopback, except in development.
func (c *Config) checkTLS() error {
	if c.TLS == nil && c.Listen != "" && !tlsx.Loopback(c.Listen) && !c.Dev { // "" is refused by parseConfig
		return errs.Wrap(module, nil, "listen %s is not loopback and there is no tls section: plain HTTP off this host is for local "+
			"development only; add \"tls\": {\"cert_file\", \"key_file\"}, or pass -dev", c.Listen)
	}
	return nil
}

// tlsListener wraps ln in TLS when cfg is set.
func tlsListener(ln net.Listener, cfg *tls.Config) net.Listener {
	if cfg == nil {
		return ln
	}
	return tls.NewListener(ln, cfg)
}
