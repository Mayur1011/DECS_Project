package cache

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestTTLExpiry(t *testing.T) {
	old := TTL
	TTL = 20 * time.Millisecond
	defer func() { TTL = old }()
	Init(10)

	CacheInsert("k", "v1")
	if ok, v := CacheGet("k"); !ok || v != "v1" {
		t.Fatalf("want hit v1, got %v %q", ok, v)
	}
	time.Sleep(30 * time.Millisecond)
	if ok, _ := CacheGet("k"); ok {
		t.Fatal("expired entry still served")
	}
	if n, _, _ := CacheGetDetails(); n != 0 {
		t.Fatalf("expired entry not removed, length=%d", n)
	}
}

// remeber to run this with -race: concurrent Get/Insert/Delete must not race or corrupt the list.
func TestConcurrentAccess(t *testing.T) {
	Init(50)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 2000; i++ {
				k := strconv.Itoa((g*i + i) % 100)
				CacheInsert(k, k)
				CacheGet(k)
				if i%7 == 0 {
					CacheDelete(k)
				}
			}
		}(g)
	}
	wg.Wait()
	if n, _, _ := CacheGetDetails(); n > 50 || n != len(cache.items) {
		t.Fatalf("length=%d items=%d", n, len(cache.items))
	}
}
