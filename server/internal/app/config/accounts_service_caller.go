package config

import (
	"crypto/rsa"
	"fmt"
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
