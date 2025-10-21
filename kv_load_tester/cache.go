// This file contains the cache package for caching functionality.

package main

import (
	"container/list"
	"sync"
)

type Cache struct {
	size int
	items map[string]*list.Element // items['key'] = pointer to list element
	evictList *list.List
	mutex sync.RWMutex 
	hits uint64
	misses uint64
}

type CacheItem struct {
	key string
	value string
}

func Cache_Create(cache_size int) *Cache {
	return &Cache{
		size: cache_size,
		items: make(map[string]*list.Element),
		evictList: list.New(),
	}
}

func (c *Cache) Cache_Get(key string) (bool, string) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	element, found := c.items[key]
	if found {
		c.hits++
		c.evictList.MoveToFront(element)
		return true, element.Value.(*CacheItem).value
	} 
	c.misses++
	return false, ""
}

func (c *Cache) Cache_Insert(key string, value string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	element, found := c.items[key]
	if found {
		c.evictList.MoveToFront(element)
		element.Value.(*CacheItem).value = value
		return
	}

	if c.evictList.Len() >= c.size {
		last_element := c.evictList.Back()
		if last_element != nil {
			key_to_remove := last_element.Value.(*CacheItem).key
			delete(c.items, key_to_remove)

			c.evictList.Remove(last_element)
		}
	}

	cache_item := &CacheItem{key: key, value: value}
	element = c.evictList.PushFront(cache_item)
	c.items[key] = element
}

