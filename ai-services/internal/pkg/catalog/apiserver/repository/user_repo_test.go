package repository

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminHashFile(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "admin-password")
	require.NoError(t, os.WriteFile(path, []byte("hash-1\n"), 0o600))

	r := NewInMemoryUserRepoWithAdminHash("uid_1", "admin", "Admin", "seeded")
	r.SetAdminHashFile(path)

	u, err := r.GetByUserName(ctx, "admin")
	require.NoError(t, err)
	assert.Equal(t, "hash-1", u.PasswordHash)

	// A rotated file is picked up on the next lookup, by name and by ID.
	require.NoError(t, os.WriteFile(path, []byte("hash-2"), 0o600))
	u, err = r.GetByID(ctx, "uid_1")
	require.NoError(t, err)
	assert.Equal(t, "hash-2", u.PasswordHash)

	// An unreadable file falls back to the seeded hash.
	require.NoError(t, os.Remove(path))
	u, err = r.GetByUserName(ctx, "admin")
	require.NoError(t, err)
	assert.Equal(t, "seeded", u.PasswordHash)
}
