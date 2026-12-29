package calls

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	stunMagicCookie uint32 = 0x2112A442

	stunBindingRequest       uint16 = 0x0001
	stunBindingSuccess       uint16 = 0x0101
	turnAllocateRequest      uint16 = 0x0003
	turnAllocateSuccess      uint16 = 0x0103
	turnAllocateError        uint16 = 0x0113
	turnRefreshRequest       uint16 = 0x0004
	turnRefreshSuccess       uint16 = 0x0104
	turnRefreshError         uint16 = 0x0114
	turnCreatePermRequest    uint16 = 0x0008
	turnCreatePermSuccess    uint16 = 0x0108
	turnCreatePermError      uint16 = 0x0118
	turnChannelBindRequest   uint16 = 0x0009
	turnChannelBindSuccess   uint16 = 0x0109
	turnChannelBindError     uint16 = 0x0119
	turnSendIndication       uint16 = 0x0016
	turnDataIndication       uint16 = 0x0017

	attrUsername           uint16 = 0x0006
	attrMessageIntegrity   uint16 = 0x0008
	attrErrorCode          uint16 = 0x0009
	attrChannelNumber      uint16 = 0x000C
	attrLifetime           uint16 = 0x000D
	attrXorPeerAddress     uint16 = 0x0012
	attrData               uint16 = 0x0013
	attrRealm              uint16 = 0x0014
	attrNonce              uint16 = 0x0015
	attrXorRelayedAddress  uint16 = 0x0016
	attrRequestedTransport uint16 = 0x0019
	attrXorMappedAddress   uint16 = 0x0020

	turnRealm           = "margeleT"
	defaultTurnLifetime = 600
)

type turnCred struct {
	password  string
	expiresAt time.Time
}

type turnAlloc struct {
	server     *STUNTURNServer
	clientAddr *net.UDPAddr
	relayConn  *net.UDPConn
	relayPort  int
	key        []byte
	mu         sync.RWMutex
	perms      map[string]time.Time
	channels   map[uint16]*net.UDPAddr
	peerToChan map[string]uint16
	expiresAt  time.Time
	closed     bool
}

// STUNTURNServer implements a pure-Go RFC 5389 STUN and RFC 5766 TURN UDP relay server.
type STUNTURNServer struct {
	conn        *net.UDPConn
	port        int
	advertiseIP net.IP
	nonce       string

	mu     sync.RWMutex
	creds  map[string]turnCred
	allocs map[string]*turnAlloc
	closed bool
}

// StartSTUNTURN starts a STUN/TURN UDP listener on listenAddr, advertising advertiseHost as its relay IPv4.
func StartSTUNTURN(listenAddr, advertiseHost string) (*STUNTURNServer, error) {
	uaddr, err := net.ResolveUDPAddr("udp4", listenAddr)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp4", uaddr)
	if err != nil {
		return nil, err
	}
	nb := make([]byte, 12)
	_, _ = rand.Read(nb)
	advIP := resolveIPv4Host(advertiseHost)
	srv := &STUNTURNServer{
		conn:        conn,
		port:        conn.LocalAddr().(*net.UDPAddr).Port,
		advertiseIP: advIP,
		nonce:       "mgl_" + hex.EncodeToString(nb),
		creds:       make(map[string]turnCred),
		allocs:      make(map[string]*turnAlloc),
	}
	go srv.serve()
	return srv, nil
}

func resolveIPv4Host(host string) net.IP {
	if ip := net.ParseIP(host); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			return v4
		}
	}
	if host != "" {
		if ips, err := net.LookupIP(host); err == nil {
			for _, ip := range ips {
				if v4 := ip.To4(); v4 != nil {
					return v4
				}
			}
		}
	}
	return net.IPv4(127, 0, 0, 1)
}

// Port returns the UDP port bound by the STUN/TURN server.
func (s *STUNTURNServer) Port() int {
	return s.port
}

// Close shuts down the STUN/TURN server and all open TURN relay allocations.
func (s *STUNTURNServer) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	for k, a := range s.allocs {
		a.close()
		delete(s.allocs, k)
	}
	s.mu.Unlock()
	return s.conn.Close()
}

// RegisterCallCredentials mints time-bounded TURN long-term credentials for a call ID.
func (s *STUNTURNServer) RegisterCallCredentials(callID int64) (username, password string) {
	var rb [12]byte
	_, _ = rand.Read(rb[:])
	username = fmt.Sprintf("u%d_%s", callID, hex.EncodeToString(rb[:4]))
	password = hex.EncodeToString(rb[4:])

	now := time.Now()
	s.mu.Lock()
	for k, c := range s.creds {
		if now.After(c.expiresAt) {
			delete(s.creds, k)
		}
	}
	s.creds[username] = turnCred{
		password:  password,
		expiresAt: now.Add(2 * time.Hour),
	}
	s.mu.Unlock()
	return username, password
}

// VerifyCredential verifies whether username currently holds active TURN credentials.
func (s *STUNTURNServer) VerifyCredential(username string) (string, bool) {
	s.mu.RLock()
	c, ok := s.creds[username]
	s.mu.RUnlock()
	if !ok || time.Now().After(c.expiresAt) {
		return "", false
	}
	return c.password, true
}

func (s *STUNTURNServer) serve() {
	buf := make([]byte, 64*1024)
	for {
		n, raddr, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			s.mu.RLock()
			closed := s.closed
			s.mu.RUnlock()
			if closed {
				return
			}
			continue
		}
		if n < 4 {
			continue
		}
		pkt := make([]byte, n)
		copy(pkt, buf[:n])
		s.handlePacket(pkt, raddr)
	}
}

func (s *STUNTURNServer) handlePacket(pkt []byte, raddr *net.UDPAddr) {
	// RFC 5766 ChannelData messages have top two bits = 01 (0x4000..0x7FFF).
	if (pkt[0] & 0xC0) == 0x40 {
		if len(pkt) < 4 {
			return
		}
		chNum := binary.BigEndian.Uint16(pkt[0:2])
		dataLen := int(binary.BigEndian.Uint16(pkt[2:4]))
		if len(pkt) < 4+dataLen {
			return
		}
		s.mu.RLock()
		alloc := s.allocs[raddr.String()]
		s.mu.RUnlock()
		if alloc != nil && !alloc.expired() {
			alloc.mu.RLock()
			peer := alloc.channels[chNum]
			alloc.mu.RUnlock()
			if peer != nil {
				_, _ = alloc.relayConn.WriteToUDP(pkt[4:4+dataLen], peer)
			}
		}
		return
	}

	if len(pkt) < 20 || binary.BigEndian.Uint32(pkt[4:8]) != stunMagicCookie {
		return
	}
	msgType := binary.BigEndian.Uint16(pkt[0:2])
	msgLen := int(binary.BigEndian.Uint16(pkt[2:4]))
	if 20+msgLen > len(pkt) {
		return
	}
	txID := pkt[8:20]
	attrs, miAttrPos := parseSTUNAttrs(pkt[20 : 20+msgLen])

	switch msgType {
	case stunBindingRequest:
		resp := buildSTUNMessage(stunBindingSuccess, txID, []stunAttr{
			encodeXorAddressAttr(attrXorMappedAddress, raddr, txID),
		}, nil)
		_, _ = s.conn.WriteToUDP(resp, raddr)

	case turnSendIndication:
		s.mu.RLock()
		alloc := s.allocs[raddr.String()]
		s.mu.RUnlock()
		if alloc == nil || alloc.expired() {
			return
		}
		peerRaw := attrs[attrXorPeerAddress]
		payload := attrs[attrData]
		peerAddr, ok := decodeXorAddressAttr(peerRaw, txID)
		if !ok || payload == nil {
			return
		}
		alloc.mu.RLock()
		permExp, permOK := alloc.perms[peerAddr.IP.String()]
		alloc.mu.RUnlock()
		if permOK && time.Now().Before(permExp) {
			_, _ = alloc.relayConn.WriteToUDP(payload, peerAddr)
		}

	case turnAllocateRequest:
		key, ok := s.authenticateRequest(pkt, raddr, txID, turnAllocateError, attrs, miAttrPos)
		if !ok {
			return
		}
		if tr := attrs[attrRequestedTransport]; len(tr) > 0 && tr[0] != 17 {
			resp := buildSTUNMessage(turnAllocateError, txID, []stunAttr{
				encodeErrorCodeAttr(442, "Unsupported Transport Protocol"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		lifetime := uint32(defaultTurnLifetime)
		if ltRaw, has := attrs[attrLifetime]; has && len(ltRaw) >= 4 {
			if reqLT := binary.BigEndian.Uint32(ltRaw[:4]); reqLT > 0 && reqLT < lifetime {
				lifetime = reqLT
			}
		}
		alloc, err := s.getOrCreateAlloc(raddr, key, lifetime)
		if err != nil {
			resp := buildSTUNMessage(turnAllocateError, txID, []stunAttr{
				encodeErrorCodeAttr(508, "Insufficient Capacity"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		relayAddr := &net.UDPAddr{IP: s.advertiseIP, Port: alloc.relayPort}
		var ltBuf [4]byte
		binary.BigEndian.PutUint32(ltBuf[:], lifetime)
		resp := buildSTUNMessage(turnAllocateSuccess, txID, []stunAttr{
			encodeXorAddressAttr(attrXorRelayedAddress, relayAddr, txID),
			{typ: attrLifetime, val: ltBuf[:]},
			encodeXorAddressAttr(attrXorMappedAddress, raddr, txID),
		}, key)
		_, _ = s.conn.WriteToUDP(resp, raddr)

	case turnRefreshRequest:
		key, ok := s.authenticateRequest(pkt, raddr, txID, turnRefreshError, attrs, miAttrPos)
		if !ok {
			return
		}
		lifetime := uint32(defaultTurnLifetime)
		if ltRaw, has := attrs[attrLifetime]; has && len(ltRaw) >= 4 {
			lifetime = binary.BigEndian.Uint32(ltRaw[:4])
		}
		s.mu.Lock()
		alloc := s.allocs[raddr.String()]
		if alloc != nil {
			if lifetime == 0 {
				alloc.close()
				delete(s.allocs, raddr.String())
			} else {
				alloc.mu.Lock()
				alloc.expiresAt = time.Now().Add(time.Duration(lifetime) * time.Second)
				alloc.mu.Unlock()
			}
		}
		s.mu.Unlock()
		if alloc == nil {
			resp := buildSTUNMessage(turnRefreshError, txID, []stunAttr{
				encodeErrorCodeAttr(437, "Allocation Mismatch"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		var ltBuf [4]byte
		binary.BigEndian.PutUint32(ltBuf[:], lifetime)
		resp := buildSTUNMessage(turnRefreshSuccess, txID, []stunAttr{
			{typ: attrLifetime, val: ltBuf[:]},
		}, key)
		_, _ = s.conn.WriteToUDP(resp, raddr)

	case turnCreatePermRequest:
		key, ok := s.authenticateRequest(pkt, raddr, txID, turnCreatePermError, attrs, miAttrPos)
		if !ok {
			return
		}
		s.mu.RLock()
		alloc := s.allocs[raddr.String()]
		s.mu.RUnlock()
		if alloc == nil || alloc.expired() {
			resp := buildSTUNMessage(turnCreatePermError, txID, []stunAttr{
				encodeErrorCodeAttr(437, "Allocation Mismatch"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		peerAddr, ok := decodeXorAddressAttr(attrs[attrXorPeerAddress], txID)
		if !ok {
			resp := buildSTUNMessage(turnCreatePermError, txID, []stunAttr{
				encodeErrorCodeAttr(400, "Bad Request"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		alloc.mu.Lock()
		alloc.perms[peerAddr.IP.String()] = time.Now().Add(5 * time.Minute)
		alloc.mu.Unlock()
		resp := buildSTUNMessage(turnCreatePermSuccess, txID, nil, key)
		_, _ = s.conn.WriteToUDP(resp, raddr)

	case turnChannelBindRequest:
		key, ok := s.authenticateRequest(pkt, raddr, txID, turnChannelBindError, attrs, miAttrPos)
		if !ok {
			return
		}
		s.mu.RLock()
		alloc := s.allocs[raddr.String()]
		s.mu.RUnlock()
		if alloc == nil || alloc.expired() {
			resp := buildSTUNMessage(turnChannelBindError, txID, []stunAttr{
				encodeErrorCodeAttr(437, "Allocation Mismatch"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		chRaw := attrs[attrChannelNumber]
		peerAddr, pOK := decodeXorAddressAttr(attrs[attrXorPeerAddress], txID)
		if len(chRaw) < 2 || !pOK {
			resp := buildSTUNMessage(turnChannelBindError, txID, []stunAttr{
				encodeErrorCodeAttr(400, "Bad Request"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		chNum := binary.BigEndian.Uint16(chRaw[:2])
		if chNum < 0x4000 || chNum > 0x7FFF {
			resp := buildSTUNMessage(turnChannelBindError, txID, []stunAttr{
				encodeErrorCodeAttr(400, "Invalid Channel Number"),
			}, key)
			_, _ = s.conn.WriteToUDP(resp, raddr)
			return
		}
		alloc.mu.Lock()
		alloc.channels[chNum] = peerAddr
		alloc.peerToChan[peerAddr.String()] = chNum
		alloc.perms[peerAddr.IP.String()] = time.Now().Add(10 * time.Minute)
		alloc.mu.Unlock()
		resp := buildSTUNMessage(turnChannelBindSuccess, txID, nil, key)
		_, _ = s.conn.WriteToUDP(resp, raddr)
	}
}

func (s *STUNTURNServer) authenticateRequest(pkt []byte, raddr *net.UDPAddr, txID []byte, errType uint16, attrs map[uint16][]byte, miAttrPos int) ([]byte, bool) {
	userBytes, hasUser := attrs[attrUsername]
	mi, hasMI := attrs[attrMessageIntegrity]
	if !hasUser || !hasMI || len(mi) != 20 || miAttrPos < 0 {
		resp := buildSTUNMessage(errType, txID, []stunAttr{
			encodeErrorCodeAttr(401, "Unauthorized"),
			{typ: attrRealm, val: []byte(turnRealm)},
			{typ: attrNonce, val: []byte(s.nonce)},
		}, nil)
		_, _ = s.conn.WriteToUDP(resp, raddr)
		return nil, false
	}
	password, ok := s.VerifyCredential(string(userBytes))
	if !ok {
		resp := buildSTUNMessage(errType, txID, []stunAttr{
			encodeErrorCodeAttr(401, "Invalid Credentials"),
			{typ: attrRealm, val: []byte(turnRealm)},
			{typ: attrNonce, val: []byte(s.nonce)},
		}, nil)
		_, _ = s.conn.WriteToUDP(resp, raddr)
		return nil, false
	}
	keySum := md5.Sum([]byte(string(userBytes) + ":" + turnRealm + ":" + password))
	key := keySum[:]

	// RFC 5389 §15.4: compute HMAC-SHA1 over message up to MESSAGE-INTEGRITY with Length set to end of MI attr.
	signed := make([]byte, miAttrPos)
	copy(signed, pkt[:miAttrPos])
	binary.BigEndian.PutUint16(signed[2:4], uint16((miAttrPos+24)-20))
	mac := hmac.New(sha1.New, key)
	mac.Write(signed)
	expected := mac.Sum(nil)
	if !hmac.Equal(expected, mi) {
		resp := buildSTUNMessage(errType, txID, []stunAttr{
			encodeErrorCodeAttr(401, "Integrity Check Failed"),
			{typ: attrRealm, val: []byte(turnRealm)},
			{typ: attrNonce, val: []byte(s.nonce)},
		}, nil)
		_, _ = s.conn.WriteToUDP(resp, raddr)
		return nil, false
	}
	return key, true
}

func (s *STUNTURNServer) getOrCreateAlloc(raddr *net.UDPAddr, key []byte, lifetime uint32) (*turnAlloc, error) {
	keyStr := raddr.String()
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.allocs[keyStr]; ok && !existing.expired() {
		existing.mu.Lock()
		existing.expiresAt = now.Add(time.Duration(lifetime) * time.Second)
		existing.mu.Unlock()
		return existing, nil
	} else if existing != nil {
		existing.close()
		delete(s.allocs, keyStr)
	}

	relayConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, err
	}
	alloc := &turnAlloc{
		server:     s,
		clientAddr: &net.UDPAddr{IP: append(net.IP(nil), raddr.IP...), Port: raddr.Port},
		relayConn:  relayConn,
		relayPort:  relayConn.LocalAddr().(*net.UDPAddr).Port,
		key:        append([]byte(nil), key...),
		perms:      make(map[string]time.Time),
		channels:   make(map[uint16]*net.UDPAddr),
		peerToChan: make(map[string]uint16),
		expiresAt:  now.Add(time.Duration(lifetime) * time.Second),
	}
	s.allocs[keyStr] = alloc
	go alloc.relayLoop()
	return alloc, nil
}

func (a *turnAlloc) expired() bool {
	a.mu.RLock()
	exp := a.closed || time.Now().After(a.expiresAt)
	a.mu.RUnlock()
	return exp
}

func (a *turnAlloc) close() {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return
	}
	a.closed = true
	a.mu.Unlock()
	_ = a.relayConn.Close()
}

func (a *turnAlloc) relayLoop() {
	buf := make([]byte, 64*1024)
	for {
		n, peerAddr, err := a.relayConn.ReadFromUDP(buf)
		if err != nil || a.expired() {
			return
		}
		a.mu.RLock()
		permExp, permOK := a.perms[peerAddr.IP.String()]
		chNum, hasChan := a.peerToChan[peerAddr.String()]
		a.mu.RUnlock()
		if !permOK || time.Now().After(permExp) {
			continue
		}
		if hasChan {
			frame := make([]byte, 4+n)
			binary.BigEndian.PutUint16(frame[0:2], chNum)
			binary.BigEndian.PutUint16(frame[2:4], uint16(n))
			copy(frame[4:], buf[:n])
			_, _ = a.server.conn.WriteToUDP(frame, a.clientAddr)
			continue
		}
		var txID [12]byte
		_, _ = rand.Read(txID[:])
		ind := buildSTUNMessage(turnDataIndication, txID[:], []stunAttr{
			encodeXorAddressAttr(attrXorPeerAddress, peerAddr, txID[:]),
			{typ: attrData, val: buf[:n]},
		}, nil)
		_, _ = a.server.conn.WriteToUDP(ind, a.clientAddr)
	}
}

type stunAttr struct {
	typ uint16
	val []byte
}

func parseSTUNAttrs(body []byte) (map[uint16][]byte, int) {
	attrs := make(map[uint16][]byte)
	miPos := -1
	pos := 0
	for pos+4 <= len(body) {
		typ := binary.BigEndian.Uint16(body[pos : pos+2])
		alen := int(binary.BigEndian.Uint16(body[pos+2 : pos+4]))
		if pos+4+alen > len(body) {
			break
		}
		if typ == attrMessageIntegrity {
			miPos = 20 + pos
		}
		attrs[typ] = body[pos+4 : pos+4+alen]
		pos += 4 + alen
		if rem := alen % 4; rem != 0 {
			pos += 4 - rem
		}
	}
	return attrs, miPos
}

func buildSTUNMessage(msgType uint16, txID []byte, attrs []stunAttr, integrityKey []byte) []byte {
	var body []byte
	for _, a := range attrs {
		var hdr [4]byte
		binary.BigEndian.PutUint16(hdr[0:2], a.typ)
		binary.BigEndian.PutUint16(hdr[2:4], uint16(len(a.val)))
		body = append(body, hdr[:]...)
		body = append(body, a.val...)
		if rem := len(a.val) % 4; rem != 0 {
			body = append(body, make([]byte, 4-rem)...)
		}
	}
	out := make([]byte, 20+len(body))
	binary.BigEndian.PutUint16(out[0:2], msgType)
	binary.BigEndian.PutUint16(out[2:4], uint16(len(body)))
	binary.BigEndian.PutUint32(out[4:8], stunMagicCookie)
	copy(out[8:20], txID)
	copy(out[20:], body)

	if len(integrityKey) > 0 {
		// Append MESSAGE-INTEGRITY over message with length adjusted to include the 24-byte attribute.
		binary.BigEndian.PutUint16(out[2:4], uint16(len(body)+24))
		mac := hmac.New(sha1.New, integrityKey)
		mac.Write(out)
		digest := mac.Sum(nil)
		var miHdr [4]byte
		binary.BigEndian.PutUint16(miHdr[0:2], attrMessageIntegrity)
		binary.BigEndian.PutUint16(miHdr[2:4], 20)
		out = append(out, miHdr[:]...)
		out = append(out, digest...)
	}
	return out
}

func encodeErrorCodeAttr(code int, reason string) stunAttr {
	classDigit := byte(code / 100)
	number := byte(code % 100)
	val := append([]byte{0x00, 0x00, classDigit, number}, []byte(reason)...)
	return stunAttr{typ: attrErrorCode, val: val}
}

func encodeXorAddressAttr(typ uint16, addr *net.UDPAddr, txID []byte) stunAttr {
	ip := addr.IP.To4()
	if ip == nil {
		ip = net.IPv4(127, 0, 0, 1)
	}
	var val [8]byte
	val[0] = 0x00
	val[1] = 0x01 // IPv4
	binary.BigEndian.PutUint16(val[2:4], uint16(addr.Port)^uint16(stunMagicCookie>>16))
	var cookieBytes [4]byte
	binary.BigEndian.PutUint32(cookieBytes[:], stunMagicCookie)
	for i := 0; i < 4; i++ {
		val[4+i] = ip[i] ^ cookieBytes[i]
	}
	_ = txID
	return stunAttr{typ: typ, val: val[:]}
}

func decodeXorAddressAttr(raw []byte, _ []byte) (*net.UDPAddr, bool) {
	if len(raw) < 8 || raw[1] != 0x01 {
		return nil, false
	}
	port := int(binary.BigEndian.Uint16(raw[2:4]) ^ uint16(stunMagicCookie>>16))
	var cookieBytes [4]byte
	binary.BigEndian.PutUint32(cookieBytes[:], stunMagicCookie)
	ip := net.IPv4(
		raw[4]^cookieBytes[0],
		raw[5]^cookieBytes[1],
		raw[6]^cookieBytes[2],
		raw[7]^cookieBytes[3],
	)
	return &net.UDPAddr{IP: ip, Port: port}, true
}
