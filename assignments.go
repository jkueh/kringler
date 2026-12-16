package kringler

import (
	"fmt"
	"slices"
)

// CreateLinearAssignments assigns each kringler to the next kringler in the list, with the last one wrapping around to
// the first.
//
// Calling this function before the list has been shuffled will result in a predictable list of assignments.
//
// Each successful call replaces k.Assignments, and returns a copy of it. If any kringler would be assigned to
// themselves, an error is returned and k.Assignments is left unchanged.
func (k *Kringler) CreateLinearAssignments() ([]KringlerAssignment, error) {
	assignments := make([]KringlerAssignment, len(k.Kringlers))
	for i, giver := range k.Kringlers {
		receiver := k.Kringlers[(i+1)%len(k.Kringlers)]
		if giver == receiver {
			return nil, fmt.Errorf("creating assignments: %q would be assigned to themselves", giver)
		}
		assignments[i] = KringlerAssignment{Giver: giver, Receiver: receiver}
	}
	k.Assignments = assignments
	return slices.Clone(assignments), nil
}
