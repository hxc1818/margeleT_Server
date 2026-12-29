package crypto

import (
	"crypto/aes"
	"fmt"
)

// EncryptIGE encrypts src with AES-256-IGE (iv must be 32 bytes, len(src) multiple of 16).
func EncryptIGE(key, iv, src []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("ige: key length must be 32, got %d", len(key))
	}
	if len(iv) != 32 {
		return nil, fmt.Errorf("ige: iv length must be 32, got %d", len(iv))
	}
	if len(src)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("ige: plaintext length %d not multiple of 16", len(src))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	dst := make([]byte, len(src))
	var xPrev, yPrev [aes.BlockSize]byte
	copy(yPrev[:], iv[:16])
	copy(xPrev[:], iv[16:32])

	var tmp [aes.BlockSize]byte
	for i := 0; i < len(src); i += aes.BlockSize {
		x := src[i : i+aes.BlockSize]
		for j := 0; j < aes.BlockSize; j++ {
			tmp[j] = x[j] ^ yPrev[j]
		}
		block.Encrypt(tmp[:], tmp[:])
		y := dst[i : i+aes.BlockSize]
		for j := 0; j < aes.BlockSize; j++ {
			y[j] = tmp[j] ^ xPrev[j]
		}
		copy(xPrev[:], x)
		copy(yPrev[:], y)
	}
	return dst, nil
}

// DecryptIGE decrypts src with AES-256-IGE (iv must be 32 bytes, len(src) multiple of 16).
func DecryptIGE(key, iv, src []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("ige: key length must be 32, got %d", len(key))
	}
	if len(iv) != 32 {
		return nil, fmt.Errorf("ige: iv length must be 32, got %d", len(iv))
	}
	if len(src)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("ige: ciphertext length %d not multiple of 16", len(src))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	dst := make([]byte, len(src))
	var xPrev, yPrev [aes.BlockSize]byte
	copy(yPrev[:], iv[:16])
	copy(xPrev[:], iv[16:32])

	var tmp [aes.BlockSize]byte
	for i := 0; i < len(src); i += aes.BlockSize {
		y := src[i : i+aes.BlockSize]
		for j := 0; j < aes.BlockSize; j++ {
			tmp[j] = y[j] ^ xPrev[j]
		}
		block.Decrypt(tmp[:], tmp[:])
		x := dst[i : i+aes.BlockSize]
		for j := 0; j < aes.BlockSize; j++ {
			x[j] = tmp[j] ^ yPrev[j]
		}
		copy(xPrev[:], x)
		copy(yPrev[:], y)
	}
	return dst, nil
}
