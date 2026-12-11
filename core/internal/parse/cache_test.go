package parse

import "testing"

func TestCachePromotesOldEntries(t *testing.T) {
	var cache Cache[int, int]
	cache.Put(-1, 42)
	for i := range MaxGenSize {
		cache.Put(i, i)
	}
	if v, ok := cache.Get(-1); !ok || v != 42 {
		t.Fatal("an old entry was lost before promotion")
	}
	for i := MaxGenSize; i < 2*MaxGenSize; i++ {
		cache.Put(i, i)
	}
	if v, ok := cache.Get(-1); !ok || v != 42 {
		t.Fatal("a promoted entry did not survive generation rotation")
	}
}

func TestCacheIsBoundedAndClears(t *testing.T) {
	var cache Cache[int, int]
	for i := range 4 * MaxGenSize {
		cache.Put(i, i*2)
		if cache.Len() > 2*MaxGenSize {
			t.Fatalf("cache grew to %d entries, want <= %d", cache.Len(), 2*MaxGenSize)
		}
	}
	if _, ok := cache.Get(0); ok {
		t.Fatal("oldest unpromoted entry was never evicted")
	}
	cache.Clear()
	if cache.Len() != 0 {
		t.Fatalf("Len after Clear = %d, want 0", cache.Len())
	}
}
