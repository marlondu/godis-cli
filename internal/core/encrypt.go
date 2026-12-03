package core

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
)

// These values are fixed so passwords saved by older versions of godis-cli
// remain readable. They obfuscate stored passwords; they are not a secret.
const (
	key = "YXILOVEYOUSOMUCH"
	iv  = "0102030405060708"
)

// Encrypt returns the AES-CBC/base64 form of text, or "" for empty text.
func Encrypt(text string) string {
	if text == "" {
		return ""
	}
	block, _ := aes.NewCipher([]byte(key)) // key is a constant 16-byte AES key
	padded := pkcs5Pad([]byte(text), block.BlockSize())
	dst := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, []byte(iv)).CryptBlocks(dst, padded)
	return base64.StdEncoding.EncodeToString(dst)
}

// Decrypt reverses Encrypt. It returns "" for empty or malformed input.
func Decrypt(text string) string {
	if text == "" {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(decoded) == 0 || len(decoded)%aes.BlockSize != 0 {
		return ""
	}
	block, _ := aes.NewCipher([]byte(key))
	dst := make([]byte, len(decoded))
	cipher.NewCBCDecrypter(block, []byte(iv)).CryptBlocks(dst, decoded)
	return string(pkcs5Unpad(dst))
}

func pkcs5Pad(src []byte, blockSize int) []byte {
	n := blockSize - len(src)%blockSize
	return append(src, bytes.Repeat([]byte{byte(n)}, n)...)
}

func pkcs5Unpad(src []byte) []byte {
	if len(src) == 0 {
		return nil
	}
	n := int(src[len(src)-1])
	if n == 0 || n > len(src) || n > aes.BlockSize {
		return nil
	}
	for _, b := range src[len(src)-n:] {
		if int(b) != n {
			return nil
		}
	}
	return src[:len(src)-n]
}
