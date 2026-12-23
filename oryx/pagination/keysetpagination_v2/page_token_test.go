// SPDX-License-Identifier: Apache-2.0

package keysetpagination

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/nacl/secretbox"
)

func TestPageTokenRollingUpgrade(t *testing.T) {
	key := [32]byte{1}
	rotated := [][32]byte{{2}, key}
	token := PageToken{cols: []Column{{Name: "id", Value: "example"}}}
	payload, err := json.Marshal(token)
	require.NoError(t, err)

	var nonce [24]byte
	_, err = rand.Read(nonce[:])
	require.NoError(t, err)

	legacy := secretbox.Seal(nonce[:], payload, &nonce, &key)
	current := token.Encrypt([][32]byte{key})
	for name, encoded := range map[string]string{"legacy": base64.URLEncoding.EncodeToString(legacy), "current": current} {
		t.Run(name, func(t *testing.T) {
			decoded, err := ParsePageToken(rotated, encoded)
			require.NoError(t, err)
			require.Equal(t, token.Columns(), decoded.Columns())
		})
	}

	_, err = ParsePageToken(rotated[:1], current)
	require.ErrorIs(t, err, ErrInvalidPaginationToken())
}
