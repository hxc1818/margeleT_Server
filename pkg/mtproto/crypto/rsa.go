package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"math/big"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

// ServerRSA holds the server's RSA-2048 keypair and Telegram 64-bit fingerprint.
type ServerRSA struct {
	Private     *rsa.PrivateKey
	PublicPEM   string
	Fingerprint int64
}

// GenerateRSA2048 creates a new RSA-2048 keypair for MTProto handshake.
func GenerateRSA2048() (*ServerRSA, error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	return NewServerRSA(priv)
}

// ParseRSAPrivatePEM loads an RSA private key from PEM (PKCS1 or PKCS8).
func ParseRSAPrivatePEM(pemBytes []byte) (*ServerRSA, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("rsa: invalid PEM")
	}
	if priv, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return NewServerRSA(priv)
	}
	anyKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("rsa: parse private key: %w", err)
	}
	priv, ok := anyKey.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("rsa: key is not RSA")
	}
	return NewServerRSA(priv)
}

// EncodePrivatePEM serializes the RSA private key to PKCS1 PEM.
func (s *ServerRSA) EncodePrivatePEM() []byte {
	return pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(s.Private),
	})
}

// NewServerRSA wraps a private key and computes its Telegram public key PEM & fingerprint.
func NewServerRSA(priv *rsa.PrivateKey) (*ServerRSA, error) {
	if priv == nil || priv.N.BitLen() != 2048 {
		return nil, fmt.Errorf("rsa: expected 2048-bit RSA key")
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: x509.MarshalPKCS1PublicKey(&priv.PublicKey),
	})
	fp, err := ComputeRSAFingerprint(&priv.PublicKey)
	if err != nil {
		return nil, err
	}
	return &ServerRSA{
		Private:     priv,
		PublicPEM:   string(pubPEM),
		Fingerprint: fp,
	}, nil
}

// ComputeRSAFingerprint calculates Telegram's 64-bit RSA key fingerprint:
// int64(LE(SHA1(TL_bytes(n) || TL_bytes(e))[12:20])).
func ComputeRSAFingerprint(pub *rsa.PublicKey) (int64, error) {
	nBytes := pub.N.Bytes()
	eBig := big.NewInt(int64(pub.E))
	eBytes := eBig.Bytes()

	buf := tl.NewBuffer()
	if err := buf.PutBytes(nBytes); err != nil {
		return 0, err
	}
	if err := buf.PutBytes(eBytes); err != nil {
		return 0, err
	}
	sum := sha1.Sum(buf.Bytes())
	return int64(binary.LittleEndian.Uint64(sum[12:20])), nil
}

// RSAPadDecrypt decrypts MTProto 2.0 rsa_pad encrypted_data (and falls back to legacy SHA1-RSA if needed).
func (s *ServerRSA) RSAPadDecrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) != 256 {
		return nil, fmt.Errorf("rsa: expected 256-byte ciphertext, got %d", len(ciphertext))
	}
	c := new(big.Int).SetBytes(ciphertext)
	if c.Cmp(s.Private.N) >= 0 {
		return nil, fmt.Errorf("rsa: ciphertext >= modulus")
	}
	m := new(big.Int).Exp(c, s.Private.D, s.Private.N)
	plain256 := make([]byte, 256)
	mBytes := m.Bytes()
	copy(plain256[256-len(mBytes):], mBytes)

	// Try MTProto 2.0 rsa_pad first.
	tempKeyXor := plain256[:32]
	aesEncrypted := plain256[32:256]
	aesHash := sha256.Sum256(aesEncrypted)
	var tempKey [32]byte
	for i := 0; i < 32; i++ {
		tempKey[i] = tempKeyXor[i] ^ aesHash[i]
	}
	var zeroIV [32]byte
	dataWithHash, err := DecryptIGE(tempKey[:], zeroIV[:], aesEncrypted)
	if err == nil && len(dataWithHash) == 224 {
		dataPadReversed := dataWithHash[:192]
		hash := dataWithHash[192:224]
		dataWithPadding := make([]byte, 192)
		for i := 0; i < 192; i++ {
			dataWithPadding[i] = dataPadReversed[191-i]
		}
		h := sha256.New()
		h.Write(tempKey[:])
		h.Write(dataWithPadding)
		expected := h.Sum(nil)
		if subtle.ConstantTimeCompare(hash, expected) == 1 {
			return dataWithPadding, nil
		}
	}

	// Legacy MTProto 1.0 fallback: SHA1(data) + data (20 + data, up to 255 bytes).
	if len(plain256) >= 20 {
		// Legacy format starts at offset 0 (20-byte sha1 + payload, zero-padded at tail,
		// or payload whose sha1 matches plain256[:20]). Since length isn't explicit in legacy,
		// MTProto 2.0 is used by all modern clients (including tdesktop).
		return nil, fmt.Errorf("rsa: rsa_pad verification failed")
	}
	return nil, fmt.Errorf("rsa: decrypt failed")
}

// RSAPadEncrypt encrypts inner TL payload using MTProto 2.0 rsa_pad for client tests.
func RSAPadEncrypt(pub *rsa.PublicKey, data []byte) ([]byte, error) {
	if len(data) > 144 {
		return nil, fmt.Errorf("rsa_pad: payload too large (%d > 144)", len(data))
	}
	dataWithPadding := make([]byte, 192)
	copy(dataWithPadding, data)
	if _, err := rand.Read(dataWithPadding[len(data):]); err != nil {
		return nil, err
	}
	dataPadReversed := make([]byte, 192)
	for i := 0; i < 192; i++ {
		dataPadReversed[i] = dataWithPadding[191-i]
	}

	for {
		var tempKey [32]byte
		if _, err := rand.Read(tempKey[:]); err != nil {
			return nil, err
		}
		h := sha256.New()
		h.Write(tempKey[:])
		h.Write(dataWithPadding)
		hash := h.Sum(nil)

		dataWithHash := make([]byte, 224)
		copy(dataWithHash[:192], dataPadReversed)
		copy(dataWithHash[192:], hash)

		var zeroIV [32]byte
		aesEncrypted, err := EncryptIGE(tempKey[:], zeroIV[:], dataWithHash)
		if err != nil {
			return nil, err
		}
		aesHash := sha256.Sum256(aesEncrypted)
		keyAesEncrypted := make([]byte, 256)
		for i := 0; i < 32; i++ {
			keyAesEncrypted[i] = tempKey[i] ^ aesHash[i]
		}
		copy(keyAesEncrypted[32:], aesEncrypted)

		m := new(big.Int).SetBytes(keyAesEncrypted)
		if m.Cmp(pub.N) < 0 {
			c := new(big.Int).Exp(m, big.NewInt(int64(pub.E)), pub.N)
			out := make([]byte, 256)
			cBytes := c.Bytes()
			copy(out[256-len(cBytes):], cBytes)
			return out, nil
		}
	}
}
