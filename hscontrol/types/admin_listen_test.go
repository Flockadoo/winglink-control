package types

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAdminListenAddr: the admin API listens on TCP only when
// admin_listen_addr is set. Unset, it stays on the unix socket alone.
func TestAdminListenAddr(t *testing.T) {
	t.Run("off by default", func(t *testing.T) {
		viper.Reset()
		require.NoError(t, LoadConfig("testdata/base-domain-not-in-server-url.yaml", true))

		cfg, err := LoadServerConfig()
		require.NoError(t, err)
		assert.Empty(t, cfg.AdminAddr)
	})

	t.Run("set", func(t *testing.T) {
		t.Setenv("HEADSCALE_ADMIN_LISTEN_ADDR", "0.0.0.0:8081")
		viper.Reset()
		require.NoError(t, LoadConfig("testdata/base-domain-not-in-server-url.yaml", true))

		cfg, err := LoadServerConfig()
		require.NoError(t, err)
		assert.Equal(t, "0.0.0.0:8081", cfg.AdminAddr)
	})
}
