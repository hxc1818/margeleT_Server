package bus

import (
	"sync"
	"sync/atomic"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

type subscriber struct {
	id        uint64
	authKeyID int64
	ch        chan tl.Object
}

// EventBus delivers real-time Updates to active MTProto sessions.
type EventBus struct {
	mu            sync.RWMutex
	subs          map[int64]map[uint64]*subscriber
	subsByAuthKey map[int64]map[uint64]*subscriber
	nextID        atomic.Uint64
}

// NewEventBus creates an in-process EventBus.
func NewEventBus() *EventBus {
	return &EventBus{
		subs:          make(map[int64]map[uint64]*subscriber),
		subsByAuthKey: make(map[int64]map[uint64]*subscriber),
	}
}

// Subscribe registers an active MTProto session channel for userID and/or authKeyID.
func (b *EventBus) Subscribe(userID, authKeyID int64) (<-chan tl.Object, func()) {
	id := b.nextID.Add(1)
	sub := &subscriber{
		id:        id,
		authKeyID: authKeyID,
		ch:        make(chan tl.Object, 128),
	}

	b.mu.Lock()
	if userID != 0 {
		if b.subs[userID] == nil {
			b.subs[userID] = make(map[uint64]*subscriber)
		}
		b.subs[userID][id] = sub
	}
	if authKeyID != 0 {
		if b.subsByAuthKey[authKeyID] == nil {
			b.subsByAuthKey[authKeyID] = make(map[uint64]*subscriber)
		}
		b.subsByAuthKey[authKeyID][id] = sub
	}
	b.mu.Unlock()

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			b.mu.Lock()
			if userID != 0 {
				if m := b.subs[userID]; m != nil {
					delete(m, id)
					if len(m) == 0 {
						delete(b.subs, userID)
					}
				}
			}
			if authKeyID != 0 {
				if m := b.subsByAuthKey[authKeyID]; m != nil {
					delete(m, id)
					if len(m) == 0 {
						delete(b.subsByAuthKey, authKeyID)
					}
				}
			}
			b.mu.Unlock()
			close(sub.ch)
		})
	}
	return sub.ch, unsub
}

func (b *EventBus) publishTargets(targets []*subscriber, update tl.Object) {
	for _, s := range targets {
		select {
		case s.ch <- update:
		default:
			// Drop if a slow client queue is saturated; client recovers via updates.getDifference.
		}
	}
}

// PublishToUser pushes update to all active sessions of userID, optionally skipping excludeAuthKeyID.
func (b *EventBus) PublishToUser(userID int64, excludeAuthKeyID int64, update tl.Object) {
	if update == nil || userID == 0 {
		return
	}
	b.mu.RLock()
	m := b.subs[userID]
	targets := make([]*subscriber, 0, len(m))
	for _, s := range m {
		if excludeAuthKeyID != 0 && s.authKeyID == excludeAuthKeyID {
			continue
		}
		targets = append(targets, s)
	}
	b.mu.RUnlock()
	b.publishTargets(targets, update)
}

// PublishToAuthKey pushes update directly to all active connections bound to authKeyID
// (including pre-login connections with userID == 0, such as QR login listeners).
func (b *EventBus) PublishToAuthKey(authKeyID int64, update tl.Object) {
	if update == nil || authKeyID == 0 {
		return
	}
	b.mu.RLock()
	m := b.subsByAuthKey[authKeyID]
	targets := make([]*subscriber, 0, len(m))
	for _, s := range m {
		targets = append(targets, s)
	}
	b.mu.RUnlock()
	b.publishTargets(targets, update)
}

// HasOnlineSession reports whether userID currently has any active MTProto push subscriber.
func (b *EventBus) HasOnlineSession(userID int64) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subs[userID]) > 0
}
