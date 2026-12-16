package kringler

import (
	"reflect"
	"testing"
)

// mustCreateLinearAssignments calls k.CreateLinearAssignments, failing the test if it returns an error.
func mustCreateLinearAssignments(t *testing.T, k *Kringler) []KringlerAssignment {
	t.Helper()
	assignments, err := k.CreateLinearAssignments()
	if err != nil {
		t.Fatalf("CreateLinearAssignments() returned an error: %v", err)
	}
	return assignments
}

// Ensure that givers appear once and only once
func TestUniqueGivers(t *testing.T) {
	assignments := mustCreateLinearAssignments(t, NewFromList(KringlersList))
	for index, assignment := range assignments {
		for innerIndex, innerAssignment := range assignments {
			if index == innerIndex { // Skip comparing to self
				continue
			}
			if assignment.Giver == innerAssignment.Giver {
				t.Error("Giver appears more than once:", assignment.Giver)
			}
		}
		t.Log(assignment.Giver, "\t->\t", assignment.Receiver)
	}
}

// Ensure that receivers appear once and only once
func TestUniqueReceivers(t *testing.T) {
	assignments := mustCreateLinearAssignments(t, NewFromList(KringlersList))
	for index, assignment := range assignments {
		for innerIndex, innerAssignment := range assignments {
			if index == innerIndex { // Skip comparing to self
				continue
			}
			if assignment.Receiver == innerAssignment.Receiver {
				t.Error("Receiver appears more than once:", assignment.Receiver)
			}
		}
		t.Log(assignment.Giver, "\t->\t", assignment.Receiver)
	}
}

// Ensure that no one gets themselves as their Kris Kringle™
func TestDifferentReceiver(t *testing.T) {
	assignments := mustCreateLinearAssignments(t, NewFromList(KringlersList))
	for _, assignment := range assignments {
		if assignment.Giver == assignment.Receiver {
			t.Error("Giver is also a receiver:", assignment.Giver)
		}
		t.Log(assignment.Giver, "\t->\t", assignment.Receiver)
	}
}

// Ensure that calling CreateLinearAssignments again after reordering the kringlers replaces the previous assignments,
// rather than appending to them and returning stale results. Regression test for #1.
func TestCreateLinearAssignmentsReplacesPrevious(t *testing.T) {
	k := NewFromList([]string{"A", "B", "C"})

	first := mustCreateLinearAssignments(t, k)
	expectedFirst := []KringlerAssignment{{Giver: "A", Receiver: "B"}, {Giver: "B", Receiver: "C"}, {Giver: "C", Receiver: "A"}}
	if !reflect.DeepEqual(first, expectedFirst) {
		t.Errorf("first call: got %v, want %v", first, expectedFirst)
	}

	k.Kringlers = []string{"C", "B", "A"}
	second := mustCreateLinearAssignments(t, k)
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

// Ensure that a list where a kringler would be assigned to themselves returns an error, rather than exiting, and leaves
// any previous assignments untouched.
func TestCreateLinearAssignmentsSelfAssignment(t *testing.T) {
	for _, tt := range []struct {
		name      string
		kringlers []string
	}{
		{name: "single kringler", kringlers: []string{"Alice"}},
		{name: "adjacent duplicates", kringlers: []string{"Alice", "Bob", "Bob"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			k := NewFromList([]string{"A", "B"})
			previous := mustCreateLinearAssignments(t, k)
			k.Kringlers = tt.kringlers

			assignments, err := k.CreateLinearAssignments()
			if err == nil {
				t.Fatalf("expected an error, got assignments %v", assignments)
			}
			if assignments != nil {
				t.Errorf("expected nil assignments on error, got %v", assignments)
			}
			if !reflect.DeepEqual(k.Assignments, previous) {
				t.Errorf("k.Assignments = %v, want previous assignments %v", k.Assignments, previous)
			}
		})
	}
}
