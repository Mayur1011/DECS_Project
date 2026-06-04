package loadbalancer

import (
	"sync"
)

type ServerPool struct {
	servers              []string
	maxServers           int
	addServerCallback    func(serverAddr string)
	removeServerCallback func(serverAddr string)
	mu                   sync.RWMutex
}

func NewServerPool(maxServers int) *ServerPool {
	return &ServerPool{
		servers:    []string{},
		maxServers: maxServers,
	}
}

func (sp *ServerPool) setAddServerCallback(callback func(serverAddr string)) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	sp.addServerCallback = callback
}

func (sp *ServerPool) setRemoveServerCallback(callback func(serverAddr string)) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	sp.removeServerCallback = callback
}

func (sp *ServerPool) AddServer(server string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	if len(sp.servers) >= sp.maxServers {
		return
	}
	// check if server already exists in the pool
	sp.servers = append(sp.servers, server)
	if sp.addServerCallback != nil {
		sp.addServerCallback(server)
	}
}

func (sp *ServerPool) GetServers() []string {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	output := make([]string, len(sp.servers))
	copy(output, sp.servers)

	return output
}
