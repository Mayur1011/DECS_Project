package loadbalancer

import (
	"log"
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

func (sp *ServerPool) AddServer(serverAddr string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	if len(sp.servers) >= sp.maxServers {
		return
	}
	// check if server already exists in the pool
	for _, server := range sp.servers {
		if server == serverAddr {
			log.Printf("[loadbalancer/serverpool.go]: Server %s already exists in the pool. Skipping addition.\n", serverAddr)
			return
		}
	}
	sp.servers = append(sp.servers, serverAddr)
	if sp.addServerCallback != nil {
		sp.addServerCallback(serverAddr)
	}
}

func (sp *ServerPool) RemoveServer(serverAddr string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if len(sp.servers) == 0 {
		return
	}

	idxToRemove := -1
	for i, server := range sp.servers {
		if server == serverAddr {
			idxToRemove = i
			break
		}
	}
	if idxToRemove == -1 {
		return
	}
	sp.servers = append(sp.servers[:idxToRemove], sp.servers[idxToRemove+1:]...)

	if sp.removeServerCallback != nil {
		sp.removeServerCallback(serverAddr)
	}
}

func (sp *ServerPool) GetServers() []string {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	output := make([]string, len(sp.servers))
	copy(output, sp.servers)

	return output
}
