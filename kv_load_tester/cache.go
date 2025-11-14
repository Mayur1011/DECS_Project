package main

import (
	// "log"
	"sync"
)

type double_Linked_List_Node struct {
	data_key string
	data_val string
	prev     *double_Linked_List_Node
	next     *double_Linked_List_Node
}

type double_Linked_List struct {
	head   *double_Linked_List_Node
	tail   *double_Linked_List_Node
	length int
}

type Cache struct {
	max_size int
	items    map[string]*double_Linked_List_Node
	lru_list *double_Linked_List
	mutex    sync.RWMutex
	hits     uint64
	misses   uint64
}

type CacheItem struct {
	key   string
	value string
}

var cache *Cache

func Cache_Create(cache_size int) {

	cache = &Cache{
		max_size: cache_size,
		items:    make(map[string]*double_Linked_List_Node),
		lru_list: &double_Linked_List{},
		mutex:    sync.RWMutex{},
		hits:     0,
		misses:   0,
	}
}

func Cache_Get_Details() (int, uint64, uint64) {
	cache.mutex.RLock()
	defer cache.mutex.RUnlock()
	return cache.lru_list.length, cache.hits, cache.misses
}

func Cache_Print() {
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

func (dll *double_Linked_List) move_To_Front(element *double_Linked_List_Node) {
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

func Cache_Get(key string) (bool, string) {
	cache.mutex.RLock()
	defer cache.mutex.RUnlock()

	element, found := cache.items[key]
	if found {
		// log.Printf("cache.go : Cache hit for key: %s", key)
		// log.Printf("cache.go : Cache size: %d", cache.lru_list.length)
		cache.hits++
		cache.lru_list.move_To_Front(element)
		// Cache_Print()
		return true, element.data_val
	}
	cache.misses++
	// log.Printf("cache.go : Total misses so far: %d", cache.misses)
	// log.Printf("cache.go : Total hits so far: %d", cache.hits)
	// Cache_Print()
	return false, "No such key found in cache"
}

func Cache_Insert(key string, value string) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	// log.Printf("cache.go : Inserting key: %s, value length: %d into cache", key, len(value))

	element, found := cache.items[key]
	if found {
		cache.lru_list.move_To_Front(element)
		element.data_val = value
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
		// log.Printf("cache.go : Cache size is 0, not inserting into cache")
		return
	}
	new_node := &double_Linked_List_Node{
		data_key: key,
		data_val: value,
		prev:     nil,
		next:     nil,
	}
	cache.lru_list.move_To_Front(new_node)
	cache.items[key] = new_node

	cache.lru_list.length++
	// Cache_Print()
}

func Cache_Delete(key string) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	if cache.lru_list.length == 0 {
		// log.Printf("cache.go : Cache is empty, cannot delete anything")
		return
	}

	element, found := cache.items[key]
	if found {
		delete(cache.items, key)
		cache.lru_list.remove(element)
		// log.Printf("cache.go : Deleted key: %s from cache", key)
	} else {
		// log.Printf("cache.go : No such key found in cache")
	}

	// Cache_Print()
}
