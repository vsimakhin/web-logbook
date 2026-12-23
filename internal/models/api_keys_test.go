package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndHashAPIKey(t *testing.T) {
	raw1, prefix1, hash1, err := GenerateAPIKey()
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(raw1, APIKeyPrefix))
	assert.Len(t, prefix1, 12)
	assert.True(t, strings.HasPrefix(raw1, prefix1))
	assert.Len(t, hash1, 64)
	assert.Equal(t, hash1, HashAPIKey(raw1))

	raw2, _, hash2, err := GenerateAPIKey()
	require.NoError(t, err)
	assert.NotEqual(t, raw1, raw2)
	assert.NotEqual(t, hash1, hash2)
}
