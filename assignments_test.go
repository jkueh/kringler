package kringler

import (
	"reflect"
	"testing"
)

func assertValidAssignments(t *testing.T, names []string, got []KringlerAssignment) {
	t.Helper()
	if len(got) != len(names) {
		t.Fatalf("got %d assignments, want %d", len(got), len(names))
	}
	givers := make(map[string]int, len(names))
	receivers := make(map[string]int, len(names))
	for _, assignment := range got {
		if assignment.Giver == assignment.Receiver {
			t.Errorf("%q is assigned to themselves", assignment.Giver)
		}
		givers[assignment.Giver]++
		receivers[assignment.Receiver]++
	}
	for _, name := range names {
		if givers[name] != 1 {
			t.Errorf("%q gives %d times, want 1", name, givers[name])
		}
		if receivers[name] != 1 {
			t.Errorf("%q receives %d times, want 1", name, receivers[name])
		}
	}
}

func TestCreateLinearAssignments(t *testing.T) {
	cases := []struct {
		name  string
		names []string
	}{
		{"two", []string{"A", "B"}},
		{"three", []string{"A", "B", "C"}},
		{"nine", reindeer()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			k := NewFromList(tc.names)
			assertValidAssignments(t, tc.names, k.CreateLinearAssignments())
			for range 100 {
				k.ShuffleKringlers()
				got := k.CreateLinearAssignments()
				assertValidAssignments(t, tc.names, got)
				for i, assignment := range got {
					want := KringlerAssignment{
						Giver:    k.Kringlers[i],
						Receiver: k.Kringlers[(i+1)%len(k.Kringlers)],
					}
					if assignment != want {
						t.Fatalf("assignment %d = %v, want %v for order %v", i, assignment, want, k.Kringlers)
					}
				}
			}
		})
	}
}

// Ensure that calling CreateLinearAssignments again after reordering the kringlers replaces the previous assignments,
// rather than appending to them and returning stale results. Regression test for #1.
func TestCreateLinearAssignmentsReplacesPrevious(t *testing.T) {
	k := NewFromList([]string{"A", "B", "C"})

	first := k.CreateLinearAssignments()
	assertValidAssignments(t, k.Kringlers, first)
	expectedFirst := []KringlerAssignment{{Giver: "A", Receiver: "B"}, {Giver: "B", Receiver: "C"}, {Giver: "C", Receiver: "A"}}
	if !reflect.DeepEqual(first, expectedFirst) {
		t.Errorf("first call: got %v, want %v", first, expectedFirst)
	}

	k.Kringlers = []string{"C", "B", "A"}
	second := k.CreateLinearAssignments()
	assertValidAssignments(t, k.Kringlers, second)
	expectedSecond := []KringlerAssignment{{Giver: "C", Receiver: "B"}, {Giver: "B", Receiver: "A"}, {Giver: "A", Receiver: "C"}}
	if !reflect.DeepEqual(second, expectedSecond) {
		t.Errorf("second call: got %v, want %v", second, expectedSecond)
	}

	if len(k.Assignments) != len(k.Kringlers) {
		t.Errorf("len(k.Assignments) = %d, want %d", len(k.Assignments), len(k.Kringlers))
	}
	if !reflect.DeepEqual(k.Assignments, expectedSecond) {
		t.Errorf("k.Assignments = %v, want %v", k.Assignments, expectedSecond)
	}
}
