package main

import (
	"encoding/json"
	"sync"

	"linearb/engine"
)

// Only finished, immutable recovery results are cached, for this application
// session. A two-entry LRU and a conservative result-size budget prevent a run
// with a very broad gap from permanently retaining an unbounded result set.
type analysisCache struct {
	mu      sync.Mutex
	entries []analysisCacheEntry
}

type analysisCacheEntry struct {
	key    string
	result engine.AnalyzeResult
	weight int
}

const analysisCacheBudget = 32 * 1024 * 1024

func analysisCacheKey(req engine.AnalyzeRequest) string {
	req.Options.Limit = 0
	req.Options.Offset = 0
	value, _ := json.Marshal(req)
	return string(value)
}

func (c *analysisCache) get(key string) (engine.AnalyzeResult, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, entry := range c.entries {
		if entry.key == key {
			copy(c.entries[1:i+1], c.entries[:i])
			c.entries[0] = entry
			return entry.result, true
		}
	}
	return engine.AnalyzeResult{}, false
}

func (c *analysisCache) put(key string, result engine.AnalyzeResult) {
	if result.Cancelled {
		return
	}
	// This is an upper-biased estimate rather than a second serialization of
	// every lexical path. The result remains valid even when it is not cached.
	weight := 0
	var count func(engine.WordResult)
	count = func(word engine.WordResult) {
		weight += 2048 + len(word.Matches)*2048 + len(word.LemmaGroups)*2048
		for _, match := range word.Matches {
			weight += len(match.RecoveryPaths) * 1024
		}
		for _, segment := range word.Segments {
			count(segment)
		}
		if word.Recovery != nil {
			for _, completion := range word.Recovery.Completions {
				weight += 8192
				for _, segment := range completion.Segments {
					count(segment)
				}
			}
		}
	}
	for _, word := range result.Words {
		count(word)
	}
	if weight > analysisCacheBudget {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	next := []analysisCacheEntry{{key: key, result: result, weight: weight}}
	for _, entry := range c.entries {
		if entry.key != key && len(next) < 2 && weight+entry.weight <= analysisCacheBudget {
			next = append(next, entry)
			weight += entry.weight
		}
	}
	c.entries = next
}
