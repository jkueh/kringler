package kringler

// KringlerAssignment pairs a gift giver with their recipient.
type KringlerAssignment struct {
	Giver    string
	Receiver string
}

// Kringler holds the participants and their gift assignments.
type Kringler struct {
	Kringlers   []string
	Assignments []KringlerAssignment
}

// New creates an empty Kringler.
func New() *Kringler {
	return &Kringler{}
}

// NewFromList creates a Kringler with the given names.
func NewFromList(kringlers []string) *Kringler {
	return &Kringler{Kringlers: kringlers}
}

// SetKringlers replaces the list of participant names.
func (k *Kringler) SetKringlers(kringlers []string) {
	k.Kringlers = kringlers
}

// AddKringler appends a participant name.
func (k *Kringler) AddKringler(kringler string) {
	k.Kringlers = append(k.Kringlers, kringler)
}
