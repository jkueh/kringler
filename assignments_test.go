package kringler

import (
	"reflect"
	"testing"
)

// Ensure that givers appear once and only once
func TestUniqueGivers(t *testing.T) {
	assignments := NewFromList(KringlersList).CreateLinearAssignments()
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
	assignments := NewFromList(KringlersList).CreateLinearAssignments()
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
	assignments := NewFromList(KringlersList).CreateLinearAssignments()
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

	first := k.CreateLinearAssignments()
	expectedFirst := []KringlerAssignment{{Giver: "A", Receiver: "B"}, {Giver: "B", Receiver: "C"}, {Giver: "C", Receiver: "A"}}
	if !reflect.DeepEqual(first, expectedFirst) {
		t.Errorf("first call: got %v, want %v", first, expectedFirst)
	}

	k.Kringlers = []string{"C", "B", "A"}
	second := k.CreateLinearAssignments()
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
