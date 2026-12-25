package cryptvfs

import (
	"bytes"
	"crypto/aes"

	"golang.org/x/crypto/xts"
)

var plainHead = []byte("SQLite format 3\x00")

func Plain(page []byte) bool { return bytes.HasPrefix(page, plainHead) }

func Opens(key, page []byte) bool {
	c, err := xts.NewCipher(aes.NewCipher, key)
	if err != nil || len(page) != PageSize {
		return false
	}
	out := make([]byte, PageSize)
	c.Decrypt(out, page, 0)
	return Plain(out)
}
