package main

import (
	"sync"
	"time"
)

type BloomFilterManager struct {
	mu       sync.Mutex
	current  map[string]time.Time
	previous map[string]time.Time
	quit     chan struct{}
}

func (b *BloomFilterManager) start() {
	b.current = make(map[string]time.Time)
	b.previous = make(map[string]time.Time)
	b.quit = make(chan struct{})
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-b.quit:
				return
			case <-ticker.C:
				b.mu.Lock()
				b.previous = b.current
				b.current = make(map[string]time.Time)
				b.mu.Unlock()
			}
		}
	}()
}

func (b *BloomFilterManager) stop() {
	close(b.quit)
}

func (b *BloomFilterManager) hasRelayed(id uint16, msgID uint16) bool {
	key := string([]byte{byte(id >> 8), byte(id & 0xff), byte(msgID >> 8), byte(msgID & 0xff)})
	b.mu.Lock()
	defer b.mu.Unlock()
	_, inCurrent := b.current[key]
	_, inPrevious := b.previous[key]
	return inCurrent || inPrevious
}

func (b *BloomFilterManager) markRelayed(id uint16, msgID uint16) {
	key := string([]byte{byte(id >> 8), byte(id & 0xff), byte(msgID >> 8), byte(msgID & 0xff)})
	b.mu.Lock()
	defer b.mu.Unlock()
	b.current[key] = time.Now()
}
