package usage

import (
	"sync"
	"time"
)

type UsageStats struct {
	Requests      int64
	Successful    int64
	Failed        int64
	Tokens        int64
	TotalLatency  time.Duration
}

type Tracker struct {
	mu      sync.Mutex
	clients map[string]*UsageStats
}

func NewTracker() *Tracker {
	return &Tracker{
		clients: make(map[string]*UsageStats),
	}
}

func (t *Tracker) Record(clientID string, success bool, tokens int64, latency time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()

	stats, exists := t.clients[clientID]

	if !exists {
		stats = &UsageStats{}
		t.clients[clientID] = stats
	}

	stats.Requests++

	if success {
		stats.Successful++
	} else {
		stats.Failed++
	}

	stats.Tokens += tokens
	stats.TotalLatency += latency
}
func (t *Tracker) Get(clientID string) UsageStats {
	t.mu.Lock()
	defer t.mu.Unlock()

	stats, exists := t.clients[clientID]

	if !exists {
		return UsageStats{}
	}

	return *stats
}
