package crypto

import (
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"fmt"
)

// AuthKeyID computes Telegram's 64-bit auth_key_id = LE(SHA1(authKey)[12:20]).
func AuthKeyID(authKey []byte) int64 {
	sum := sha1.Sum(authKey)
	return int64(binary.LittleEndian.Uint64(sum[12:20]))
}

// ComputeMsgKey computes MTProto 2.0 msg_key = SHA256(authKey[88+x : 120+x] || plaintext)[8:24].
// fromServer=false => x=0 (client -> server); fromServer=true => x=8 (server -> client).
func ComputeMsgKey(authKey []byte, plaintext []byte, fromServer bool) [16]byte {
	x := 0
	if fromServer {
		x = 8
	}
	h := sha256.New()
	h.Write(authKey[88+x : 88+x+32])
	h.Write(plaintext)
	sum := h.Sum(nil)
	var out [16]byte
	copy(out[:], sum[8:24])
	return out
}

// DeriveAESKeyIV derives the 32-byte AES key and 32-byte AES IV for MTProto 2.0.
// fromServer=false => x=0 (client -> server); fromServer=true => x=8 (server -> client).
func DeriveAESKeyIV(authKey []byte, msgKey [16]byte, fromServer bool) (aesKey, aesIV [32]byte) {
	x := 0
	if fromServer {
		x = 8
	}
	ha := sha256.New()
	ha.Write(msgKey[:])
	ha.Write(authKey[x : x+36])
	sha256A := ha.Sum(nil)

	hb := sha256.New()
	hb.Write(authKey[40+x : 40+x+36])
	hb.Write(msgKey[:])
	sha256B := hb.Sum(nil)

	copy(aesKey[0:8], sha256A[0:8])
	copy(aesKey[8:24], sha256B[8:24])
	copy(aesKey[24:32], sha256A[24:32])

	copy(aesIV[0:8], sha256B[0:8])
	copy(aesIV[8:24], sha256A[8:24])
	copy(aesIV[24:32], sha256B[24:32])
	return aesKey, aesIV
}

// EncryptMessage wraps salt + session_id + msg_id + seq_no + msg_len + payload + random padding
// into an MTProto 2.0 encrypted packet: auth_key_id(8) || msg_key(16) || ciphertext.
func EncryptMessage(authKey []byte, salt, sessionID, msgID int64, seqNo int32, payload []byte, fromServer bool, padRand []byte) ([]byte, error) {
	if len(authKey) != 256 {
		return nil, fmt.Errorf("kdf: auth_key must be 256 bytes, got %d", len(authKey))
	}
	baseLen := 32 + len(payload)
	padLen := 12 + (16-(baseLen+12)%16)%16
	if padLen < 12 {
		padLen += 16
	}
	plaintext := make([]byte, baseLen+padLen)
	binary.LittleEndian.PutUint64(plaintext[0:8], uint64(salt))
	binary.LittleEndian.PutUint64(plaintext[8:16], uint64(sessionID))
	binary.LittleEndian.PutUint64(plaintext[16:24], uint64(msgID))
	binary.LittleEndian.PutUint32(plaintext[24:28], uint32(seqNo))
	binary.LittleEndian.PutUint32(plaintext[28:32], uint32(len(payload)))
	copy(plaintext[32:32+len(payload)], payload)
	copy(plaintext[baseLen:], padRand[:padLen])

	msgKey := ComputeMsgKey(authKey, plaintext, fromServer)
	aesKey, aesIV := DeriveAESKeyIV(authKey, msgKey, fromServer)
	encrypted, err := EncryptIGE(aesKey[:], aesIV[:], plaintext)
	if err != nil {
		return nil, err
	}

	out := make([]byte, 8+16+len(encrypted))
	binary.LittleEndian.PutUint64(out[0:8], uint64(AuthKeyID(authKey)))
	copy(out[8:24], msgKey[:])
	copy(out[24:], encrypted)
	return out, nil
}

// DecryptedEnvelope holds fields unpacked from an MTProto 2.0 encrypted packet.
type DecryptedEnvelope struct {
	Salt      int64
	SessionID int64
	MsgID     int64
	SeqNo     int32
	Payload   []byte
}

// DecryptMessage decrypts and verifies an MTProto 2.0 packet (after auth_key_id(8) || msg_key(16) || ciphertext).
func DecryptMessage(authKey []byte, packet []byte, fromServer bool) (*DecryptedEnvelope, error) {
	if len(authKey) != 256 {
		return nil, fmt.Errorf("kdf: auth_key must be 256 bytes, got %d", len(authKey))
	}
	if len(packet) < 24+32 || (len(packet)-24)%16 != 0 {
		return nil, fmt.Errorf("kdf: invalid encrypted packet size %d", len(packet))
	}
	var msgKey [16]byte
	copy(msgKey[:], packet[8:24])
	aesKey, aesIV := DeriveAESKeyIV(authKey, msgKey, fromServer)
	plaintext, err := DecryptIGE(aesKey[:], aesIV[:], packet[24:])
	if err != nil {
		return nil, err
	}
	expectedMsgKey := ComputeMsgKey(authKey, plaintext, fromServer)
	if subtle.ConstantTimeCompare(msgKey[:], expectedMsgKey[:]) != 1 {
		return nil, fmt.Errorf("kdf: msg_key verification failed")
	}

	salt := int64(binary.LittleEndian.Uint64(plaintext[0:8]))
	sessionID := int64(binary.LittleEndian.Uint64(plaintext[8:16]))
	msgID := int64(binary.LittleEndian.Uint64(plaintext[16:24]))
	seqNo := int32(binary.LittleEndian.Uint32(plaintext[24:28]))
	msgLen := int(binary.LittleEndian.Uint32(plaintext[28:32]))

	if msgLen < 0 || 32+msgLen > len(plaintext) {
		return nil, fmt.Errorf("kdf: invalid inner message length %d (plaintext %d)", msgLen, len(plaintext))
	}
	padLen := len(plaintext) - (32 + msgLen)
	if padLen < 12 || padLen > 1024 {
		return nil, fmt.Errorf("kdf: invalid MTProto 2.0 padding length %d", padLen)
	}
	payload := make([]byte, msgLen)
	copy(payload, plaintext[32:32+msgLen])
	return &DecryptedEnvelope{
		Salt:      salt,
		SessionID: sessionID,
		MsgID:     msgID,
		SeqNo:     seqNo,
		Payload:   payload,
	}, nil
}
