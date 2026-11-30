package app

import "testing"

func TestSeedCommentCountsAreUniqueAndAboveFifteen(t *testing.T) {
	if len(seedCommentCounts) < len(seedTopics) {
		t.Fatalf("%d comment counts for %d topics", len(seedCommentCounts), len(seedTopics))
	}
	seen := map[int]bool{}
	for _, count := range seedCommentCounts[:len(seedTopics)] {
		if count <= 15 || seen[count] {
			t.Fatalf("count %d is <= 15 or duplicated", count)
		}
		seen[count] = true
	}
}
