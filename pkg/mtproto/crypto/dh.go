package crypto

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math/big"
)

// TelegramGoodPrimeBytes is the standard 2048-bit Telegram safe prime (g = 3).
var TelegramGoodPrimeBytes = []byte{
	0xC7, 0x1C, 0xAE, 0xB9, 0xC6, 0xB1, 0xC9, 0x04, 0x8E, 0x6C, 0x52, 0x2F, 0x70, 0xF1, 0x3F, 0x73,
	0x98, 0x0D, 0x40, 0x23, 0x8E, 0x3E, 0x21, 0xC1, 0x49, 0x34, 0xD0, 0x37, 0x56, 0x3D, 0x93, 0x0F,
	0x48, 0x19, 0x8A, 0x0A, 0xA7, 0xC1, 0x40, 0x58, 0x22, 0x94, 0x93, 0xD2, 0x25, 0x30, 0xF4, 0xDB,
	0xFA, 0x33, 0x6F, 0x6E, 0x0A, 0xC9, 0x25, 0x13, 0x95, 0x43, 0xAE, 0xD4, 0x4C, 0xCE, 0x7C, 0x37,
	0x20, 0xFD, 0x51, 0xF6, 0x94, 0x58, 0x70, 0x5A, 0xC6, 0x8C, 0xD4, 0xFE, 0x6B, 0x6B, 0x13, 0xAB,
	0xDC, 0x97, 0x46, 0x51, 0x29, 0x69, 0x32, 0x84, 0x54, 0xF1, 0x8F, 0xAF, 0x8C, 0x59, 0x5F, 0x64,
	0x24, 0x77, 0xFE, 0x96, 0xBB, 0x2A, 0x94, 0x1D, 0x5B, 0xCD, 0x1D, 0x4A, 0xC8, 0xCC, 0x49, 0x88,
	0x07, 0x08, 0xFA, 0x9B, 0x37, 0x8E, 0x3C, 0x4F, 0x3A, 0x90, 0x60, 0xBE, 0xE6, 0x7C, 0xF9, 0xA4,
	0xA4, 0xA6, 0x95, 0x81, 0x10, 0x51, 0x90, 0x7E, 0x16, 0x27, 0x53, 0xB5, 0x6B, 0x0F, 0x6B, 0x41,
	0x0D, 0xBA, 0x74, 0xD8, 0xA8, 0x4B, 0x2A, 0x14, 0xB3, 0x14, 0x4E, 0x0E, 0xF1, 0x28, 0x47, 0x54,
	0xFD, 0x17, 0xED, 0x95, 0x0D, 0x59, 0x65, 0xB4, 0xB9, 0xDD, 0x46, 0x58, 0x2D, 0xB1, 0x17, 0x8D,
	0x16, 0x9C, 0x6B, 0xC4, 0x65, 0xB0, 0xD6, 0xFF, 0x9C, 0xA3, 0x92, 0x8F, 0xEF, 0x5B, 0x9A, 0xE4,
	0xE4, 0x18, 0xFC, 0x15, 0xE8, 0x3E, 0xBE, 0xA0, 0xF8, 0x7F, 0xA9, 0xFF, 0x5E, 0xED, 0x70, 0x05,
	0x0D, 0xED, 0x28, 0x49, 0xF4, 0x7B, 0xF9, 0x59, 0xD9, 0x56, 0x85, 0x0C, 0xE9, 0x29, 0x85, 0x1F,
	0x0D, 0x81, 0x15, 0xF6, 0x35, 0xB1, 0x05, 0xEE, 0x2E, 0x4E, 0x15, 0xD0, 0x4B, 0x24, 0x54, 0xBF,
	0x6F, 0x4F, 0xAD, 0xF0, 0x34, 0xB1, 0x04, 0x03, 0x11, 0x9C, 0xD8, 0xE3, 0xB9, 0x2F, 0xCC, 0x5B,
}

const TelegramDHGenerator = 3

var telegramGoodPrime = new(big.Int).SetBytes(TelegramGoodPrimeBytes)

// GeneratePQ generates a 63-bit composite pq = p * q where p < q are distinct 31-bit primes.
func GeneratePQ() (pq, p, q []byte, err error) {
	pBig, err := rand.Prime(rand.Reader, 31)
	if err != nil {
		return nil, nil, nil, err
	}
	var qBig *big.Int
	for {
		qBig, err = rand.Prime(rand.Reader, 31)
		if err != nil {
			return nil, nil, nil, err
		}
		if pBig.Cmp(qBig) != 0 {
			break
		}
	}
	if pBig.Cmp(qBig) > 0 {
		pBig, qBig = qBig, pBig
	}
	pqBig := new(big.Int).Mul(pBig, qBig)
	return pqBig.Bytes(), pBig.Bytes(), qBig.Bytes(), nil
}

// FactorPQ factors a 64-bit pq into p < q (used by E2E client tests).
func FactorPQ(pqBytes []byte) (pBytes, qBytes []byte, err error) {
	if len(pqBytes) > 8 {
		return nil, nil, fmt.Errorf("dh: pq too large (%d bytes)", len(pqBytes))
	}
	n := new(big.Int).SetBytes(pqBytes).Uint64()
	if n < 4 {
		return nil, nil, fmt.Errorf("dh: invalid pq %d", n)
	}
	p := pollardRho(n)
	if p == 0 || p == n || n%p != 0 {
		return nil, nil, fmt.Errorf("dh: failed to factor pq %d", n)
	}
	q := n / p
	if p > q {
		p, q = q, p
	}
	return new(big.Int).SetUint64(p).Bytes(), new(big.Int).SetUint64(q).Bytes(), nil
}

func pollardRho(n uint64) uint64 {
	if n%2 == 0 {
		return 2
	}
	var c uint64 = 1
	for c < 20 {
		var x, y, d uint64 = 2, 2, 1
		for d == 1 {
			x = mulMod(x, x, n) + c
			if x >= n {
				x -= n
			}
			y = mulMod(y, y, n) + c
			if y >= n {
				y -= n
			}
			y = mulMod(y, y, n) + c
			if y >= n {
				y -= n
			}
			var diff uint64
			if x > y {
				diff = x - y
			} else {
				diff = y - x
			}
			d = gcd64(diff, n)
		}
		if d < n {
			return d
		}
		c++
	}
	return 0
}

func mulMod(a, b, m uint64) uint64 {
	res := new(big.Int).Mul(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
	res.Mod(res, new(big.Int).SetUint64(m))
	return res.Uint64()
}

func gcd64(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// GenerateDHKeyPair generates random 2048-bit exponent a and public g_a = g^a mod p.
func GenerateDHKeyPair() (aBytes, gaBytes []byte, err error) {
	g := big.NewInt(TelegramDHGenerator)
	for {
		aBytes = make([]byte, 256)
		if _, err := rand.Read(aBytes); err != nil {
			return nil, nil, err
		}
		a := new(big.Int).SetBytes(aBytes)
		ga := new(big.Int).Exp(g, a, telegramGoodPrime)
		if CheckDHModExp(ga) {
			return aBytes, ga.Bytes(), nil
		}
	}
}

// CheckDHModExp verifies Telegram's safety bounds on g_a or g_b: 2^(2048-64) < x < p - 2^(2048-64).
func CheckDHModExp(x *big.Int) bool {
	if x.Sign() <= 0 || x.Cmp(telegramGoodPrime) >= 0 {
		return false
	}
	diff := new(big.Int).Sub(telegramGoodPrime, x)
	const minBits = 2048 - 64
	return x.BitLen() >= minBits && diff.BitLen() >= minBits
}

// ComputeDHSharedKey computes auth_key = (peerPub)^privExp mod p, left-padded to 256 bytes.
func ComputeDHSharedKey(privExpBytes, peerPubBytes []byte) ([]byte, error) {
	peerPub := new(big.Int).SetBytes(peerPubBytes)
	if !CheckDHModExp(peerPub) {
		return nil, fmt.Errorf("dh: peer public value failed safety bounds")
	}
	privExp := new(big.Int).SetBytes(privExpBytes)
	shared := new(big.Int).Exp(peerPub, privExp, telegramGoodPrime)
	out := make([]byte, 256)
	sb := shared.Bytes()
	if len(sb) > 256 {
		return nil, fmt.Errorf("dh: shared key exceeds 256 bytes")
	}
	copy(out[256-len(sb):], sb)
	return out, nil
}

// DeriveTmpAESKeyIV computes temp AES-256 key and IV from new_nonce and server_nonce for DH inner encryption.
func DeriveTmpAESKeyIV(newNonce [32]byte, serverNonce [16]byte) (tmpKey, tmpIV [32]byte) {
	h1 := sha1.New()
	h1.Write(newNonce[:])
	h1.Write(serverNonce[:])
	sha1NS := h1.Sum(nil)

	h2 := sha1.New()
	h2.Write(serverNonce[:])
	h2.Write(newNonce[:])
	sha1SN := h2.Sum(nil)

	h3 := sha1.New()
	h3.Write(newNonce[:])
	h3.Write(newNonce[:])
	sha1NN := h3.Sum(nil)

	copy(tmpKey[0:20], sha1NS)
	copy(tmpKey[20:32], sha1SN[0:12])

	copy(tmpIV[0:8], sha1SN[12:20])
	copy(tmpIV[8:28], sha1NN)
	copy(tmpIV[28:32], newNonce[0:4])
	return tmpKey, tmpIV
}

// ComputeNewNonceHash computes new_nonce_hash{1,2,3} = SHA1(new_nonce || [kindByte] || auth_key_aux_hash)[4:20].
func ComputeNewNonceHash(newNonce [32]byte, kindByte byte, authKey []byte) [16]byte {
	akSum := sha1.Sum(authKey)
	auxHash := akSum[0:8]

	h := sha1.New()
	h.Write(newNonce[:])
	h.Write([]byte{kindByte})
	h.Write(auxHash)
	sum := h.Sum(nil)

	var out [16]byte
	copy(out[:], sum[4:20])
	return out
}

// InitialServerSalt derives initial 64-bit salt = LE(new_nonce[0:8] XOR server_nonce[0:8]).
func InitialServerSalt(newNonce [32]byte, serverNonce [16]byte) int64 {
	var b [8]byte
	for i := 0; i < 8; i++ {
		b[i] = newNonce[i] ^ serverNonce[i]
	}
	return int64(binary.LittleEndian.Uint64(b[:]))
}
