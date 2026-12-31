package store

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/auth"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
)

// ErrNotFound is returned when a record does not exist.
var ErrNotFound = errors.New("record not found")

// Store is the persistence contract the HTTP layer depends on.
type Store interface {
	CreateKey(record APIKeyRecord) error
	KeyByHash(hash string) (APIKeyRecord, bool)
	ListKeys() []APIKeyRecord
	SetKeyEnabled(id string, enabled bool) error
	DeleteKey(id string) error
	TouchKey(id string, at time.Time)
	CreatePolicy(record PolicyRecord) error
	ListPolicies() []ratelimit.Policy
	ListPolicyRecords() []PolicyRecord
	DeletePolicy(id string) error
	AppendUsage(record UsageRecord)
	RecentUsage(limit int) []UsageRecord
}

// MemoryStore is a concurrency-safe in-memory Store. Data resets on restart,
// which suits local development; use the PostgreSQL schema for persistence.
type MemoryStore struct {
	mu       sync.RWMutex
	keys     map[string]APIKeyRecord
	policies map[string]PolicyRecord
	usage    []UsageRecord
	maxUsage int
}

// NewMemoryStore creates an empty store retaining the newest 1000 usage rows.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		keys: map[string]APIKeyRecord{}, policies: map[string]PolicyRecord{},
		maxUsage: 1000,
	}
}

func (s *MemoryStore) CreateKey(record APIKeyRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if record.ID == "" {
		return fmt.Errorf("api key id is required")
	}
	if _, exists := s.keys[record.ID]; exists {
		return fmt.Errorf("api key %q already exists", record.ID)
	}
	s.keys[record.ID] = record
	return nil
}

func (s *MemoryStore) KeyByHash(hash string) (APIKeyRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, key := range s.keys {
		if auth.VerifyHash(hash, key.Hash) {
			return key, true
		}
	}
	return APIKeyRecord{}, false
}

func (s *MemoryStore) ListKeys() []APIKeyRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]APIKeyRecord, 0, len(s.keys))
	for _, key := range s.keys {
		out = append(out, key)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (s *MemoryStore) SetKeyEnabled(id string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.keys[id]
	if !ok {
		return ErrNotFound
	}
	key.Enabled = enabled
	s.keys[id] = key
	return nil
}

func (s *MemoryStore) DeleteKey(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[id]; !ok {
		return ErrNotFound
	}
	delete(s.keys, id)
	return nil
}

func (s *MemoryStore) TouchKey(id string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key, ok := s.keys[id]; ok {
		key.LastUsedAt = &at
		s.keys[id] = key
	}
}

func (s *MemoryStore) CreatePolicy(record PolicyRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if record.ID == "" {
		return fmt.Errorf("policy id is required")
	}
	if _, exists := s.policies[record.ID]; exists {
		return fmt.Errorf("policy %q already exists", record.ID)
	}
	s.policies[record.ID] = record
	return nil
}

func (s *MemoryStore) ListPolicies() []ratelimit.Policy {
	records := s.ListPolicyRecords()
	out := make([]ratelimit.Policy, 0, len(records))
	for _, record := range records {
		out = append(out, record.Policy)
	}
	return out
}

func (s *MemoryStore) ListPolicyRecords() []PolicyRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]PolicyRecord, 0, len(s.policies))
	for _, record := range s.policies {
		out = append(out, record)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (s *MemoryStore) DeletePolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[id]; !ok {
		return ErrNotFound
	}
	delete(s.policies, id)
	return nil
}

func (s *MemoryStore) AppendUsage(record UsageRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.usage = append(s.usage, record)
	if len(s.usage) > s.maxUsage {
		s.usage = s.usage[len(s.usage)-s.maxUsage:]
	}
}

func (s *MemoryStore) RecentUsage(limit int) []UsageRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.usage) {
		limit = len(s.usage)
	}
	out := make([]UsageRecord, 0, limit)
	for i := len(s.usage) - 1; i >= len(s.usage)-limit; i-- {
		out = append(out, s.usage[i])
	}
	return out
}
