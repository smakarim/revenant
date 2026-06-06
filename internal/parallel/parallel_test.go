package parallel

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestFlatMapAggregates(t *testing.T) {
	items := []int{1, 2, 3, 4}
	got := FlatMap(context.Background(), items, 2, func(_ context.Context, n int) []int {
		return []int{n, n * 10}
	})
	if len(got) != 8 {
		t.Fatalf("want 8 results, got %d", len(got))
	}
	sum := 0
	for _, v := range got {
		sum += v
	}
	if sum != 110 {
		t.Fatalf("sum = %d, want 110", sum)
	}
}

func TestFlatMapRespectsLimit(t *testing.T) {
	var inFlight, maxSeen int32
	items := make([]int, 40)
	FlatMap(context.Background(), items, 4, func(_ context.Context, _ int) []int {
		n := atomic.AddInt32(&inFlight, 1)
		for {
			m := atomic.LoadInt32(&maxSeen)
			if n <= m || atomic.CompareAndSwapInt32(&maxSeen, m, n) {
				break
			}
		}
		time.Sleep(2 * time.Millisecond)
		atomic.AddInt32(&inFlight, -1)
		return nil
	})
	if maxSeen > 4 {
		t.Fatalf("max concurrent = %d, want <= 4", maxSeen)
	}
	if maxSeen < 2 {
		t.Fatalf("expected real concurrency, max = %d", maxSeen)
	}
}

func TestFlatMapToleratesNilAndSerialLimit(t *testing.T) {
	items := []int{1, 2, 3}
	got := FlatMap(context.Background(), items, 0, func(_ context.Context, n int) []int {
		if n == 2 {
			return nil
		}
		return []int{n}
	})
	if len(got) != 2 {
		t.Fatalf("want 2 (nil tolerated, limit<1 => serial), got %d", len(got))
	}
}
