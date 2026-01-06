package sqlite

import (
	"fmt"
	"math"
	"testing"

	"github.com/google/uuid"
)

func TestGetShardDistribution(t *testing.T) {
	// 1. Setup Adapter with distinct dummy shards
	// Reset the cache to ensure we are testing the hash function and not just cache hits if any
	UserShardCache = make(map[string]*Shard)

	numShards := 10
	shards := make([]*Shard, numShards)

	// Create distinct pointers
	for i := 0; i < numShards; i++ {
		shards[i] = &Shard{}
	}

	adapter := &Adapter{
		shards: shards,
	}

	// Map generic shard pointer to index for counting
	shardToIndex := make(map[*Shard]int)
	for i, s := range shards {
		shardToIndex[s] = i
	}

	// 2. Constants for the test
	iterations := 100000
	expectedPerShard := float64(iterations) / float64(numShards)
	tolerance := 0.05 // 5%

	// 3. Run the loop
	counts := make(map[int]int)

	for i := 0; i < iterations; i++ {
		uid := uuid.New().String()
		selectedShard := adapter.GetShard(uid)

		idx, ok := shardToIndex[selectedShard]
		if !ok {
			t.Fatalf("Returned shard not found in configuration")
		}
		counts[idx]++
	}

	// 4. Verify distribution
	fmt.Printf("Distribution for %d iterations over %d shards:\n", iterations, numShards)
	for i := 0; i < numShards; i++ {
		count := counts[i]
		diff := math.Abs(float64(count) - expectedPerShard)
		percentageDiff := diff / expectedPerShard

		fmt.Printf("Shard %d: %d hits (%.2f%% deviation)\n", i, count, percentageDiff*100)

		if percentageDiff > tolerance {
			t.Errorf("Shard %d has %d hits, which is outside tolerance of %.2f%% (expected %.0f)",
				i, count, tolerance*100, expectedPerShard)
		}
	}
}
