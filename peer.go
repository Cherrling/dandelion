package main

import (
	"sort"
	"sync"
	"time"
)

const (
	peerTimeout   = 30 * time.Second
	cleanInterval = 10 * time.Second
)

type Peer struct {
	ID        uint16
	Addr      Addr
	FirstSeen time.Time
	LastSeen  time.Time
}

func (p Peer) Key() string {
	return p.Addr.String()
}

type PeerManager struct {
	mu    sync.RWMutex
	peers map[string]*Peer // keyed by addr string
}

func NewPeerManager() *PeerManager {
	return &PeerManager{peers: make(map[string]*Peer)}
}

// AddOrUpdate returns true if this is a new peer.
func (pm *PeerManager) AddOrUpdate(id uint16, addr Addr) bool {
	key := addr.String()
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if existing, ok := pm.peers[key]; ok {
		if id != 0 {
			existing.ID = id
		}
		existing.LastSeen = time.Now()
		return false
	}
	now := time.Now()
	pm.peers[key] = &Peer{ID: id, Addr: addr, FirstSeen: now, LastSeen: now}
	return true
}

func (pm *PeerManager) HasAddr(addr Addr) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	_, ok := pm.peers[addr.String()]
	return ok
}

func (pm *PeerManager) RemoveByAddr(addr Addr) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	delete(pm.peers, addr.String())
}

func (pm *PeerManager) All() []Peer {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	peers := make([]Peer, 0, len(pm.peers))
	for _, p := range pm.peers {
		peers = append(peers, *p)
	}
	sort.Slice(peers, func(i, j int) bool {
		return peers[i].FirstSeen.Before(peers[j].FirstSeen)
	})
	return peers
}

func (pm *PeerManager) Count() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return len(pm.peers)
}

// Addrs returns all peer addresses (for gossiping).
func (pm *PeerManager) Addrs() []Addr {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	addrs := make([]Addr, 0, len(pm.peers))
	for _, p := range pm.peers {
		addrs = append(addrs, p.Addr)
	}
	return addrs
}

// Clean removes peers not seen within the timeout.
func (pm *PeerManager) Clean() (removed int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	cutoff := time.Now().Add(-peerTimeout)
	for key, p := range pm.peers {
		if p.LastSeen.Before(cutoff) {
			delete(pm.peers, key)
			removed++
		}
	}
	return
}
