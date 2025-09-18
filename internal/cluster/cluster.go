package cluster

import (
	"context"
	"sync"
	"time"
)

type Node struct {
	ID      string
	GRPCAddr string
}

type HeartbeatStatus struct {
	LastSeen time.Time
	Alive    bool
}

// Membership manages nodes, heartbeats and replication factor.
type Membership struct {
	mutex             sync.RWMutex
	nodes             map[string]Node
	heartbeats        map[string]*HeartbeatStatus
	replicationFactor int
	heartbeatTTL      time.Duration
}

func NewMembership(replicationFactor int, heartbeatTTL time.Duration) *Membership {
	if replicationFactor <= 0 {
		replicationFactor = 3
	}
	if heartbeatTTL <= 0 {
		heartbeatTTL = 5 * time.Second
	}
	return &Membership{
		nodes:             make(map[string]Node),
		heartbeats:        make(map[string]*HeartbeatStatus),
		replicationFactor: replicationFactor,
		heartbeatTTL:      heartbeatTTL,
	}
}

func (m *Membership) AddNode(node Node) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.nodes[node.ID] = node
	m.heartbeats[node.ID] = &HeartbeatStatus{LastSeen: time.Now(), Alive: true}
}

func (m *Membership) RemoveNode(nodeID string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.nodes, nodeID)
	delete(m.heartbeats, nodeID)
}

func (m *Membership) Nodes() []Node {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	res := make([]Node, 0, len(m.nodes))
	for _, n := range m.nodes {
		res = append(res, n)
	}
	return res
}

func (m *Membership) MarkHeartbeat(nodeID string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if hb, ok := m.heartbeats[nodeID]; ok {
		hb.LastSeen = time.Now()
		hb.Alive = true
	}
}

func (m *Membership) Monitor(ctx context.Context, onFailure func(deadNodeID string)) {
	t := time.NewTicker(m.heartbeatTTL / 2)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.check(onFailure)
		}
	}
}

func (m *Membership) check(onFailure func(deadNodeID string)) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	now := time.Now()
	for id, hb := range m.heartbeats {
		if hb.Alive && now.Sub(hb.LastSeen) > m.heartbeatTTL {
			hb.Alive = false
			if onFailure != nil {
				onFailure(id)
			}
		}
	}
}


