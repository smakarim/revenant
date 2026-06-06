// Package parallel provides a bounded worker pool for fanning out independent work.
package parallel

import (
	"context"
	"sync"
)

// FlatMap runs fn over items with at most `limit` concurrent workers (limit < 1 is
// treated as 1) and returns all fn results concatenated. The order of the returned
// slice is not significant; callers correlate/sort downstream. fn may return nil.
func FlatMap[T any, R any](ctx context.Context, items []T, limit int, fn func(context.Context, T) []R) []R {
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		out []R
	)
	for _, it := range items {
		it := it
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			res := fn(ctx, it)
			if len(res) > 0 {
				mu.Lock()
				out = append(out, res...)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return out
}
