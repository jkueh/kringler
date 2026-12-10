package kringler

import (
	"slices"
	"testing"
)

func TestShuffleChangesOrder(t *testing.T) {
	original := []string{"Alice", "Bob", "Carol", "Dave", "Eve", "Frank", "Grace", "Heidi", "Ivan"}
	kringler := NewFromList(slices.Clone(original))

	// The original order is a valid result, and it may occur more than once.
	for range 100 {
		if !slices.Equal(kringler.ShuffleKringlers(), original) {
			return
		}
	}
	t.Fatal("ShuffleKringlers() kept the original order in all 100 attempts")
}

func TestShuffleIsPermutation(t *testing.T) {
	input := []string{"Alice", "Bob", "Carol", "Dave", "Eve", "Frank"}
	kringler := NewFromList(slices.Clone(input))

	shuffled := kringler.ShuffleKringlers()
	if !slices.Equal(shuffled, kringler.Kringlers) {
		t.Fatalf("ShuffleKringlers() returned %v, but the stored order is %v", shuffled, kringler.Kringlers)
	}

	want := slices.Clone(input)
	got := slices.Clone(shuffled)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("ShuffleKringlers() = %v, which is not a permutation of %v", shuffled, input)
	}

	// The returned slice must be a copy, not an alias of the internal list.
	if len(shuffled) > 0 && &shuffled[0] == &kringler.Kringlers[0] {
		t.Error("ShuffleKringlers() returned a slice aliasing the internal list")
	}
}
