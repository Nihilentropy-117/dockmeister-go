package stack

import (
	"context"
	"sort"
	"sync"
)

type Manager struct {
	discovery *Discovery
	stacks    []*Stack
	mu        sync.RWMutex
}

func NewManager(stacksDir string) (*Manager, error) {
	disc, err := NewDiscovery(stacksDir)
	if err != nil {
		return nil, err
	}
	return &Manager{discovery: disc}, nil
}

func (m *Manager) LoadStacks(ctx context.Context) ([]*Stack, error) {
	stacks, err := m.discovery.Scan(ctx)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.stacks = stacks
	m.mu.Unlock()

	return stacks, nil
}

func (m *Manager) GetStacks() []*Stack {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stacks
}

func (m *Manager) GetStack(name string) *Stack {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.stacks {
		if s.Name == name {
			return s
		}
	}
	return nil
}

func (m *Manager) SetEnabled(name string, enabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.stacks {
		if s.Name == name {
			s.Enabled = enabled
			return
		}
	}
}

func (m *Manager) SetFavorite(name string, fav bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.stacks {
		if s.Name == name {
			s.Favorite = fav
			return
		}
	}
}

// SortStacks sorts: favorites first, then alpha, disabled at bottom.
func SortStacks(stacks []*Stack) {
	sort.SliceStable(stacks, func(i, j int) bool {
		a, b := stacks[i], stacks[j]
		if a.Enabled != b.Enabled {
			return a.Enabled
		}
		if a.Favorite != b.Favorite {
			return a.Favorite
		}
		return a.Name < b.Name
	})
}

func (m *Manager) Watch(ctx context.Context) <-chan StacksChangedEvent {
	return m.discovery.Watch(ctx)
}

func (m *Manager) Close() error {
	return m.discovery.Close()
}
