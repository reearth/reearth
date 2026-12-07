package config

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newKeyPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestAccountsAPIConfig_ServiceCaller(t *testing.T) {
	keyPEM := newKeyPEM(t)
	full := AccountsAPIConfig{
		Host:      "https://accounts.example.com",
		Timeout:   5,
		Audience:  "https://accounts",
		ClientID:  "visualizer",
		TokenURL:  "https://idp.example.com/oauth/token",
		ClientKey: keyPEM,
	}

	t.Run("off when none are set", func(t *testing.T) {
		sc, err := AccountsAPIConfig{Host: "http://accounts", Timeout: 5}.ServiceCaller()
		assert.NoError(t, err)
		assert.Nil(t, sc)
	})

	t.Run("on when all are set", func(t *testing.T) {
		sc, err := full.ServiceCaller()
		require.NoError(t, err)
		require.NotNil(t, sc)
		assert.Equal(t, full.Host, sc.Host)
		assert.Equal(t, 5, sc.Timeout)
		assert.Equal(t, full.TokenURL, sc.TokenURL)
		assert.Equal(t, "visualizer", sc.ClientID)
		assert.Equal(t, "https://accounts", sc.Audience)
		assert.NotNil(t, sc.Key)
	})

	t.Run("partial settings name the missing env vars", func(t *testing.T) {
		c := full
		c.TokenURL = ""
		c.ClientKey = ""
		sc, err := c.ServiceCaller()
		require.Error(t, err)
		assert.Nil(t, sc)
		assert.Contains(t, err.Error(), "REEARTH_ACCOUNTSAPI_TOKENURL")
		assert.Contains(t, err.Error(), "REEARTH_ACCOUNTSAPI_CLIENTKEY")
		assert.NotContains(t, err.Error(), "REEARTH_ACCOUNTSAPI_CLIENTID")
		assert.NotContains(t, err.Error(), "visualizer")
	})

	t.Run("a key that does not parse is refused without quoting it", func(t *testing.T) {
		garbage := "SENTINEL-not-a-key-0123456789"
		for name, key := range map[string]string{
			"not PEM":      garbage,
			"broken PEM":   string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte(garbage)})),
			"wrong header": strings.Replace(keyPEM, "PRIVATE KEY", "PUBLIC KEY", 2),
		} {
			t.Run(name, func(t *testing.T) {
				c := full
				c.ClientKey = key
				sc, err := c.ServiceCaller()
				require.Error(t, err)
				assert.Nil(t, sc)
				assert.Contains(t, err.Error(), "REEARTH_ACCOUNTSAPI_CLIENTKEY")
				assert.NotContains(t, err.Error(), garbage)
				assert.NotContains(t, err.Error(), "-----BEGIN")
				assert.NotContains(t, err.Error(), keyPEM[40:80])
			})
		}
	})
}
