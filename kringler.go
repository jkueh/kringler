package kringler

import "slices"

type KringlerAssignment struct {
	Giver    string
	Receiver string
}

type Kringler struct {
	Kringlers   []string
	Assignments []KringlerAssignment
}

func New() *Kringler {
	return &Kringler{}
}

// NewFromList returns a new Kringler whose kringlers list is a copy of the given slice.
//
// The caller's slice is never modified by later operations such as ShuffleKringlers or AddKringler.
func NewFromList(kringlers []string) *Kringler {
	k := New()
	k.SetKringlers(kringlers)
	return k
}

// SetKringlers replaces the kringlers list with a copy of the given slice, and clears any existing assignments, as they
// were made from the previous list.
//
// The caller's slice is never modified by later operations such as ShuffleKringlers or AddKringler.
func (k *Kringler) SetKringlers(kringlers []string) {
	k.Kringlers = slices.Clone(kringlers)
	k.Assignments = nil
}

// Adds a kringler to the list
func (k *Kringler) AddKringler(kringler string) {
	k.Kringlers = append(k.Kringlers, kringler)
}
