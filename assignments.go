package kringler

import "log"

// CreateAssignments creates the assignments for the kringlers, by assigning each kringler to the next kringler in the
// list.
//
// Calling this function before the list has been shuffled will result in a predictable list of assignments.
//
// Each call replaces k.Assignments with a fresh set of assignments built from the current order of k.Kringlers. The
// returned slice is a copy, so modifying it does not affect k.Assignments.
func (k *Kringler) CreateLinearAssignments() []KringlerAssignment {
	kringlersLength := len(k.Kringlers)
	assignments := make([]KringlerAssignment, 0, kringlersLength)
	for index, kringler := range k.Kringlers {
		target := k.Kringlers[(index+1)%kringlersLength]
		if kringler == target {
			log.Fatalln("Unable to determine target for kringler:", kringler)
		}
		assignments = append(assignments, KringlerAssignment{Giver: kringler, Receiver: target})
	}
	k.Assignments = assignments

	out := make([]KringlerAssignment, kringlersLength)
	copy(out, assignments)
	return out
}
