package cache

import (
	"sync"
	"time"
)

// TTL bounds how long a stale entry can live (e.g. after key ownership moves between servers).
var TTL = 30 * time.Second

type double_Linked_List_Node struct {
	data_key   string
	data_val   string
	expires_at time.Time
	prev       *double_Linked_List_Node
	next       *double_Linked_List_Node
}

type double_Linked_List struct {
	head   *double_Linked_List_Node
	tail   *double_Linked_List_Node
	length int
}

type Cache struct {
	max_size int
	items    map[string]*double_Linked_List_Node
	lru_list *double_Linked_List // useful when removing data from the cache
	mutex    sync.RWMutex
	hits     uint64
	misses   uint64
}

var cache *Cache

func Init(cache_size int) {

	cache = &Cache{
		max_size: cache_size,
		items:    make(map[string]*double_Linked_List_Node),
		lru_list: &double_Linked_List{},
		mutex:    sync.RWMutex{},
		hits:     0,
		misses:   0,
	}
}

func CacheGetDetails() (int, uint64, uint64) {
	cache.mutex.RLock()
	defer cache.mutex.RUnlock()
	return cache.lru_list.length, cache.hits, cache.misses
}

func CachePrint() {
	if cache.lru_list.length == 0 {
		println("Cache is empty...")
		return
	}

	println("Cache data:")
	current_node := cache.lru_list.head
	for current_node != nil {
		println("Key:", current_node.data_key, "Value:", current_node.data_val)
		current_node = current_node.next
	}
}

func (dll *double_Linked_List) moveToFront(element *double_Linked_List_Node) {
	// LRU : Moving the latest accessed element to the front of the list
	if dll.head == element {
		return
	}
	if element.prev != nil {
		element.prev.next = element.next
	}
	if element.next != nil {
		element.next.prev = element.prev
	}
	if dll.tail == element {
		dll.tail = element.prev
	}

	element.prev = nil
	element.next = dll.head
	if dll.head != nil {
		dll.head.prev = element
	}
	dll.head = element
	if dll.tail == nil {
		dll.tail = element
	}
}

func (dll *double_Linked_List) remove(element *double_Linked_List_Node) {
	if element == dll.head {
		dll.head = element.next
	}
	if element == dll.tail {
		dll.tail = element.prev
	}
	if element.prev != nil {
		element.prev.next = element.next
	}
	if element.next != nil {
		element.next.prev = element.prev
	}
	dll.length--
}

func CacheGet(key string) (bool, string) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	element, found := cache.items[key]
	if found && time.Now().After(element.expires_at) {
		// expired: drop it and treat as a miss so the caller re-reads the DB (future work is to add a async worker thread like to remove entry after timer expires)
		delete(cache.items, key)
		cache.lru_list.remove(element)
		found = false
	}
	if found {
		cache.hits++
		cache.lru_list.moveToFront(element)
		return true, element.data_val
	}
	cache.misses++
	return false, "No such key found in cache"
}

func CacheInsert(key string, value string) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	element, found := cache.items[key]
	if found {
		cache.lru_list.moveToFront(element)
		element.data_val = value
		element.expires_at = time.Now().Add(TTL)
		return
	}

	if cache.lru_list.length >= cache.max_size {
		last_element := cache.lru_list.tail
		if last_element != nil {
			key_to_remove := last_element.data_key
			delete(cache.items, key_to_remove)

			cache.lru_list.remove(last_element)
		}
	}

	if cache.max_size == 0 {
		return
	}
	new_node := &double_Linked_List_Node{
		data_key:   key,
		data_val:   value,
		expires_at: time.Now().Add(TTL),
	}
	cache.lru_list.moveToFront(new_node)
	cache.items[key] = new_node

	cache.lru_list.length++
}

func CacheDelete(key string) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	if cache.lru_list.length == 0 {
		return
	}

	element, found := cache.items[key]
	if found {
		delete(cache.items, key)
		cache.lru_list.remove(element)
	} else {
	}
}
