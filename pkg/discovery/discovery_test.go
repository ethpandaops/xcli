package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveLabBackendPath(t *testing.T) {
	t.Parallel()

	log := logrus.New()

	t.Run("prefers unified lab/backend when go.mod exists", func(t *testing.T) {
		t.Parallel()

		base := t.TempDir()
		labDir := filepath.Join(base, "lab")
		unifiedBackend := filepath.Join(labDir, "backend")
		standaloneBackend := filepath.Join(base, "lab-backend")

		require.NoError(t, os.MkdirAll(unifiedBackend, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(unifiedBackend, "go.mod"), []byte("module github.com/ethpandaops/lab/backend\n"), 0o600))

		d := NewDiscovery(log, base)
		assert.Equal(t, unifiedBackend, d.resolveLabBackendPath(labDir, standaloneBackend))
	})

	t.Run("falls back to standalone lab-backend when unified backend absent", func(t *testing.T) {
		t.Parallel()

		base := t.TempDir()
		labDir := filepath.Join(base, "lab")
		standaloneBackend := filepath.Join(base, "lab-backend")

		require.NoError(t, os.MkdirAll(labDir, 0o755))

		d := NewDiscovery(log, base)
		assert.Equal(t, standaloneBackend, d.resolveLabBackendPath(labDir, standaloneBackend))
	})
}
