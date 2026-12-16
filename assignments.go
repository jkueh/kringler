package kringler

import (
	"log"
	"slices"
)

// CreateLinearAssignments assigns each kringler to the next kringler in the list, with the last one wrapping around to
// the first.
//
// Calling this function before the list has been shuffled will result in a predictable list of assignments.
//
// Each call replaces k.Assignments, and returns a copy of it.
func (k *Kringler) CreateLinearAssignments() []KringlerAssignment {
	assignments := make([]KringlerAssignment, len(k.Kringlers))
	for i, giver := range k.Kringlers {
		receiver := k.Kringlers[(i+1)%len(k.Kringlers)]
		if giver == receiver {
			log.Fatalln("Unable to determine target for kringler:", giver)
		}
		assignments[i] = KringlerAssignment{Giver: giver, Receiver: receiver}
	}
	k.Assignments = assignments
	return slices.Clone(assignments)
}
