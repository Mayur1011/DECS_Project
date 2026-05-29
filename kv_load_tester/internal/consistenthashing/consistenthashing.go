package consistenthashing

import (
	"log"
	"sort"
	"strconv"

	"github.com/cespare/xxhash"
)

type HashRing struct {
	hashFunc          func(string) uint64
	replicasPerServer int
	hashRing          []int
	serverIdxToAddr   map[int]string
}

// TODO: Add the functionality to use our own hash function
func CreateHashRing(replicasPerServer int) *HashRing {
	return &HashRing{
		hashFunc:          xxhash.Sum64String,
		replicasPerServer: replicasPerServer,
		serverIdxToAddr:   make(map[int]string),
	}
}

func (hr *HashRing) AddServerToRing(serverAddr string) {
	for i := 0; i < hr.replicasPerServer; i++ {
		uniqueReplicaKey := serverAddr + "#" + strconv.Itoa(i)
		hashValue := int(hr.hashFunc(uniqueReplicaKey))
		hr.hashRing = append(hr.hashRing, hashValue)
		hr.serverIdxToAddr[hashValue] = serverAddr
	}
	sort.Ints(hr.hashRing)
}

func (hr *HashRing) GetServerForKey(key string) string {
	if len(hr.hashRing) == 0 {
		log.Printf("[consistenthashing/consistenthashing.go]: No servers in the hash ring.")
		return ""
	}
	keyHash := int(hr.hashFunc(key))
	serverIdx := sort.SearchInts(hr.hashRing, keyHash)
	if serverIdx == len(hr.hashRing) {
		serverIdx = 0
	}
	return hr.serverIdxToAddr[hr.hashRing[serverIdx]]
}
