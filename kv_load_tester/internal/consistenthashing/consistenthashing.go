package consistenthashing

import (
	"log"
	"sort"
	"strconv"
	"sync"

	"github.com/cespare/xxhash"
)

type HashRing struct {
	hashFunc          func(string) uint64
	replicasPerServer int
	hashRing          []uint64
	serverIdxToAddr   map[uint64]string
	mu                sync.RWMutex
}

// TODO: Add the functionality to use our own hash function
func CreateHashRing(replicasPerServer int) *HashRing {
	return &HashRing{
		hashFunc:          xxhash.Sum64String,
		replicasPerServer: replicasPerServer,
		hashRing:          []uint64{},
		serverIdxToAddr:   make(map[uint64]string),
	}
}

func (hr *HashRing) AddServerToRing(serverAddr string) {
	hr.mu.Lock()
	defer hr.mu.Unlock()

	for i := 0; i < hr.replicasPerServer; i++ {
		uniqueReplicaKey := serverAddr + "#" + strconv.Itoa(i)

		hashValue := hr.hashFunc(uniqueReplicaKey) // if the hash value is same for two servers, then the newest server will be only present in the hash map and also the hash ring will have two entries of same hash value because we are just appending the hash value to the ring. (For now i am ignorin the server if hash value is already present in the hash ring)

		if _, exists := hr.serverIdxToAddr[hashValue]; exists {
			log.Printf("[consistenthashing/consistenthashing.go]: Hash collision detected for server %s with hash value %d. Skipping this replica.\n", serverAddr, hashValue)
			continue
		}

		hr.hashRing = append(hr.hashRing, hashValue)
		hr.serverIdxToAddr[hashValue] = serverAddr
	}
	sort.Slice(hr.hashRing, func(i, j int) bool {
		return hr.hashRing[i] < hr.hashRing[j]
	})

	log.Printf("[consistenthashing/consistenthashing.go]: Added server %s to the hash ring with %d replicas.\n", serverAddr, hr.replicasPerServer)
}

func (hr *HashRing) GetServerForKey(key string) string {
	hr.mu.RLock()
	defer hr.mu.RUnlock()

	if len(hr.hashRing) == 0 {
		log.Printf("[consistenthashing/consistenthashing.go]: No servers in the hash ring.")
		return ""
	}

	keyHash := hr.hashFunc(key)

	serverIdx := sort.Search(len(hr.hashRing), func(i int) bool {
		return hr.hashRing[i] >= keyHash
	})
	//	serverIdx := sort.SearchInts(hr.hashRing, keyHash)

	if serverIdx == len(hr.hashRing) {
		serverIdx = 0
	}
	return hr.serverIdxToAddr[hr.hashRing[serverIdx]]
}

func (hr *HashRing) RemoveServerFromRing(serverAddr string) {
	hr.mu.Lock()
	defer hr.mu.Unlock()

	if serverAddr == "" {
		log.Printf("[consistenthashing/consistenthashing.go]: Cannot remove an empty server address from the hash ring.")
		return
	}

	serversToRemove := []uint64{} // indices of the hash ring to remove
	for i := 0; i < hr.replicasPerServer; i++ {
		uniqueReplicaKey := serverAddr + "#" + strconv.Itoa(i)
		hashValue := hr.hashFunc(uniqueReplicaKey)

		if _, exists := hr.serverIdxToAddr[hashValue]; exists && hr.serverIdxToAddr[hashValue] == serverAddr {
			serversToRemove = append(serversToRemove, hashValue)
			delete(hr.serverIdxToAddr, hashValue)
		}
	}

	newHashRing := []uint64{}
	for _, hashValue := range hr.hashRing {
		for _, hashToremove := range serversToRemove {
			if hashValue == hashToremove {
				goto SkipHashValue // something new
			}
		}
		newHashRing = append(newHashRing, hashValue)
	SkipHashValue:
	}

	hr.hashRing = newHashRing

	// for _, hashValue := range serversToRemove {
	// 	idxToRemove := sort.SearchInts(hr.hashRing, hashValue)
	// 	if idxToRemove < len(hr.hashRing) && hr.hashRing[idxToRemove] == hashValue {
	// 		hr.hashRing = append(hr.hashRing[:idxToRemove], hr.hashRing[idxToRemove+1:]...)
	// 	}
	// }
	log.Printf(
		"[consistenthashing]: removed server from hash ring=%s replicas_removed=%d remaining_nodes=%d",
		serverAddr,
		len(serversToRemove),
		len(hr.hashRing),
	)
}
