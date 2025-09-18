package hashring

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Ring implements a consistent hashing ring with virtual nodes.
// Thread-safe for concurrent access.
type Ring struct {
	mutex           sync.RWMutex
	replicas        int // virtual nodes per physical node
	nodeHashes      []uint32
	hashToNodeID    map[uint32]string
	nodeIDToHashes  map[string][]uint32
}

func NewRing(virtualReplicas int) *Ring {
	if virtualReplicas <= 0 {
		virtualReplicas = 100
	}
	return &Ring{
		replicas:       virtualReplicas,
		hashToNodeID:   make(map[uint32]string),
		nodeIDToHashes: make(map[string][]uint32),
	}
}

func (r *Ring) hashKey(key string) uint32 {
	// Use SHA1 and take first 4 bytes as uint32 for stable distribution
	h := sha1.Sum([]byte(key))
	return binary.BigEndian.Uint32(h[0:4])
}

// AddNode adds a physical node with given id.
func (r *Ring) AddNode(nodeID string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if _, exists := r.nodeIDToHashes[nodeID]; exists {
		return
	}
	var hashes []uint32
	for i := 0; i < r.replicas; i++ {
		vnKey := fmt.Sprintf("%s#%d", nodeID, i)
		h := r.hashKey(vnKey)
		hashes = append(hashes, h)
		r.hashToNodeID[h] = nodeID
		r.nodeHashes = append(r.nodeHashes, h)
	}
	sort.Slice(r.nodeHashes, func(i, j int) bool { return r.nodeHashes[i] < r.nodeHashes[j] })
	r.nodeIDToHashes[nodeID] = hashes
}

// RemoveNode removes a node and its virtual nodes.
func (r *Ring) RemoveNode(nodeID string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	hashes, ok := r.nodeIDToHashes[nodeID]
	if !ok {
		return
	}
	delete(r.nodeIDToHashes, nodeID)
	for _, h := range hashes {
		delete(r.hashToNodeID, h)
	}
	// rebuild nodeHashes
	var nh []uint32
	for h := range r.hashToNodeID {
		nh = append(nh, h)
	}
	sort.Slice(nh, func(i, j int) bool { return nh[i] < nh[j] })
	r.nodeHashes = nh
}

// Get returns the node responsible for the key.
func (r *Ring) Get(key string) (string, bool) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	if len(r.nodeHashes) == 0 {
		return "", false
	}
	kh := r.hashKey(key)
	i := sort.Search(len(r.nodeHashes), func(i int) bool { return r.nodeHashes[i] >= kh })
	if i == len(r.nodeHashes) {
		i = 0
	}
	nodeID := r.hashToNodeID[r.nodeHashes[i]]
	return nodeID, true
}

// GetN returns N distinct nodes for the key for replication.
func (r *Ring) GetN(key string, n int) []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	if n <= 0 || len(r.nodeHashes) == 0 {
		return nil
	}
	if n > len(r.nodeIDToHashes) {
		n = len(r.nodeIDToHashes)
	}
	kh := r.hashKey(key)
	start := sort.Search(len(r.nodeHashes), func(i int) bool { return r.nodeHashes[i] >= kh })
	if start == len(r.nodeHashes) {
		start = 0
	}
	result := make([]string, 0, n)
	seen := make(map[string]struct{})
	for i := 0; len(result) < n && i < len(r.nodeHashes)*2; i++ { // guard
		idx := (start + i) % len(r.nodeHashes)
		nodeID := r.hashToNodeID[r.nodeHashes[idx]]
		if _, ok := seen[nodeID]; ok {
			continue
		}
		seen[nodeID] = struct{}{}
		result = append(result, nodeID)
	}
	return result
}

// Nodes returns list of physical node IDs.
func (r *Ring) Nodes() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	ids := make([]string, 0, len(r.nodeIDToHashes))
	for id := range r.nodeIDToHashes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (r *Ring) String() string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	var b strings.Builder
	b.WriteString("Ring[")
	b.WriteString(strconv.Itoa(len(r.nodeIDToHashes)))
	b.WriteString(" nodes]")
	return b.String()
}


