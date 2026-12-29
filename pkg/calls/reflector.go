package calls

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"sync"
)

// Reflector implements a Telegram-compatible UDP media reflector for 1:1 VoIP calls.
// Every packet carries a 16-byte peer_tag header identifying a call leg and is forwarded
// to the paired remote leg's last observed UDP address.
type Reflector struct {
	conn   *net.UDPConn
	port   int
	mu     sync.RWMutex
	pairs  map[[16]byte]*reflectorLeg
	closed chan struct{}
	once   sync.Once
}

type reflectorLeg struct {
	tag       [16]byte
	peerTag   [16]byte
	addr      *net.UDPAddr
	relayed   uint64
}

// StartReflector starts listening for UDP media packets on addr (e.g. "127.0.0.1:0" or ":32000").
func StartReflector(addr string) (*Reflector, error) {
	udpAddr, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp4", udpAddr)
	if err != nil {
		return nil, err
	}
	localPort := conn.LocalAddr().(*net.UDPAddr).Port
	r := &Reflector{
		conn:   conn,
		port:   localPort,
		pairs:  make(map[[16]byte]*reflectorLeg),
		closed: make(chan struct{}),
	}
	go r.serve()
	return r, nil
}

// Port returns the bound UDP port.
func (r *Reflector) Port() int {
	return r.port
}

// RegisterCall creates two paired 16-byte peer tags for caller and callee.
func (r *Reflector) RegisterCall() (tagA, tagB [16]byte, err error) {
	if _, err = rand.Read(tagA[:]); err != nil {
		return
	}
	if _, err = rand.Read(tagB[:]); err != nil {
		return
	}
	r.mu.Lock()
	r.pairs[tagA] = &reflectorLeg{tag: tagA, peerTag: tagB}
	r.pairs[tagB] = &reflectorLeg{tag: tagB, peerTag: tagA}
	r.mu.Unlock()
	return tagA, tagB, nil
}

// RegisterPair registers caller-selected or database-persisted peer tags explicitly.
func (r *Reflector) RegisterPair(tagA, tagB [16]byte) {
	r.mu.Lock()
	r.pairs[tagA] = &reflectorLeg{tag: tagA, peerTag: tagB}
	r.pairs[tagB] = &reflectorLeg{tag: tagB, peerTag: tagA}
	r.mu.Unlock()
}

// Stats returns relayed packet count for a given peer tag.
func (r *Reflector) Stats(tag [16]byte) uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if leg, ok := r.pairs[tag]; ok {
		return leg.relayed
	}
	return 0
}

// Close shuts down the UDP reflector listener.
func (r *Reflector) Close() error {
	r.once.Do(func() {
		close(r.closed)
		_ = r.conn.Close()
	})
	return nil
}

func (r *Reflector) serve() {
	buf := make([]byte, 65536)
	for {
		n, remote, err := r.conn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-r.closed:
				return
			default:
				continue
			}
		}
		if n < 16 {
			continue
		}
		var tag [16]byte
		copy(tag[:], buf[:16])

		r.mu.Lock()
		srcLeg, ok := r.pairs[tag]
		if !ok {
			r.mu.Unlock()
			continue
		}
		srcLeg.addr = remote
		dstLeg := r.pairs[srcLeg.peerTag]
		var dstAddr *net.UDPAddr
		var dstTag [16]byte
		if dstLeg != nil && dstLeg.addr != nil {
			dstAddr = dstLeg.addr
			dstTag = dstLeg.tag
			srcLeg.relayed++
		}
		r.mu.Unlock()

		if dstAddr != nil {
			pkt := make([]byte, n)
			copy(pkt, buf[:n])
			// Rewrite peer_tag header to destination leg's expected tag (or keep if identical).
			copy(pkt[:16], dstTag[:])
			_, _ = r.conn.WriteToUDP(pkt, dstAddr)
		}
	}
}

// FormatTagHex returns a readable hex representation for logging.
func FormatTagHex(tag [16]byte) string {
	return hex.EncodeToString(tag[:])
}

// AddrString builds an endpoint string for PhoneConnection TL structs.
func (r *Reflector) AddrString(host string) string {
	return fmt.Sprintf("%s:%d", host, r.port)
}
