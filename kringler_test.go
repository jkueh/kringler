package kringler

import (
	"slices"
	"testing"
)

func reindeer() []string {
	return []string{
		"Dasher",
		"Dancer",
		"Prancer",
		"Vixen",
		"Comet",
		"Cupid",
		"Donner",
		"Blitzen",
		"Rudolph",
	}
}

// newTestList returns a fresh list of kringlers, so tests don't share (and mutate) the same backing array.
func newTestList() []string {
	return []string{"Alice", "Bob", "Carol", "Dave", "Erin", "Frank", "Grace", "Heidi", "Ivan"}
}

func TestNewFromListCopiesInput(t *testing.T) {
	names := newTestList()
	want := slices.Clone(names)

	k := NewFromList(names)
	for range 10 {
		k.ShuffleKringlers()
	}

	if !slices.Equal(names, want) {
		t.Errorf("ShuffleKringlers modified the slice passed to NewFromList: got %v, want %v", names, want)
	}
}

func TestSetKringlersCopiesInput(t *testing.T) {
	names := newTestList()
	want := slices.Clone(names)

	k := New()
	k.SetKringlers(names)
	for range 10 {
		k.ShuffleKringlers()
	}

	if !slices.Equal(names, want) {
		t.Errorf("ShuffleKringlers modified the slice passed to SetKringlers: got %v, want %v", names, want)
	}
}

func TestAddKringlerDoesNotWriteToCallerBackingArray(t *testing.T) {
	names := make([]string, 2, 10)
	names[0], names[1] = "Alice", "Bob"

	k := NewFromList(names)
	k.AddKringler("Carol")

	if got := names[:3][2]; got != "" {
		t.Errorf("AddKringler wrote into the caller's backing array: names[:3][2] = %q, want \"\"", got)
	}
}

func TestSetKringlersClearsAssignments(t *testing.T) {
	k := NewFromList(newTestList())
	k.CreateLinearAssignments()
	if len(k.Assignments) == 0 {
		t.Fatal("expected assignments to be created")
	}

	k.SetKringlers([]string{"Xavier", "Yvonne", "Zach"})

	if len(k.Assignments) != 0 {
		t.Errorf("SetKringlers did not clear existing assignments: got %v", k.Assignments)
	}
}
