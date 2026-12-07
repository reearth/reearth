package config

import (
	"crypto/rsa"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/reearth/reearth-accounts/server/pkg/servicetoken"
)

type ServiceCallerConfig struct {
	Host     string
	Timeout  int
	TokenURL string
	ClientID string
	Audience string
	Key      *rsa.PrivateKey
}

// ServiceCaller returns nil when none of the service caller settings are set.
func (c AccountsAPIConfig) ServiceCaller() (*ServiceCallerConfig, error) {
	settings := []struct{ env, value string }{
		{"REEARTH_ACCOUNTSAPI_AUDIENCE", c.Audience},
		{"REEARTH_ACCOUNTSAPI_CLIENTID", c.ClientID},
		{"REEARTH_ACCOUNTSAPI_TOKENURL", c.TokenURL},
		{"REEARTH_ACCOUNTSAPI_CLIENTKEY", c.ClientKey},
	}
	var missing []string
	for _, s := range settings {
		if s.value == "" {
			missing = append(missing, s.env)
		}
	}
	if len(missing) == len(settings) {
		return nil, nil
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("accounts service caller: set all or none of the service caller settings; missing %s", strings.Join(missing, ", "))
	}

	if err := requireSecureURL("REEARTH_ACCOUNTSAPI_TOKENURL", c.TokenURL); err != nil {
		return nil, err
	}
	if err := requireSecureURL("REEARTH_ACCOUNTSAPI_HOST", c.Host); err != nil {
		return nil, err
	}

	key, err := servicetoken.ParsePrivateKeyPEM([]byte(c.ClientKey))
	if err != nil {
		return nil, fmt.Errorf("accounts service caller: REEARTH_ACCOUNTSAPI_CLIENTKEY: %w", err)
	}

	return &ServiceCallerConfig{
		Host:     c.Host,
		Timeout:  c.Timeout,
		TokenURL: c.TokenURL,
		ClientID: c.ClientID,
		Audience: c.Audience,
		Key:      key,
	}, nil
}

// requireSecureURL allows plain http only for a host on this machine or a
// single-label name such as a compose service, as accounts ADR-0002 does.
func requireSecureURL(env, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return fmt.Errorf("accounts service caller: %s is not an absolute URL", env)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if isLocalHost(u.Hostname()) {
			return nil
		}
	}
	return fmt.Errorf("accounts service caller: %s must use https unless its host is local", env)
}

func isLocalHost(host string) bool {
	host = strings.ToLower(host)
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return !strings.Contains(host, ".")
}
