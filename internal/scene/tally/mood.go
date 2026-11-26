package tally

// MoodKind is the kind of a Mood.
type MoodKind int

const (
	// MoodEmpty: nobody is present. One walking out isn't.
	MoodEmpty MoodKind = iota
	// MoodCalm: everyone present is idle.
	MoodCalm
	// MoodRunning: nobody waits on their user and someone is at work.
	MoodRunning
	// MoodAlert: someone waits on their user, which outranks everything.
	MoodAlert
)

// Mood is an office's mood, which the board's words and the sign's light read.
type Mood struct {
	Kind MoodKind
	// Agents is how many make the mood: those waiting under MoodAlert, those at
	// work under MoodRunning, 0 otherwise.
	Agents int
}

// MoodOf is the mood of an office of c.
func MoodOf(c Counts) Mood {
	switch {
	case c.RequiresAction > 0:
		return Mood{MoodAlert, c.RequiresAction}
	case c.Running > 0:
		return Mood{MoodRunning, c.Running}
	case c.Idle > 0:
		return Mood{Kind: MoodCalm}
	}
	return Mood{}
}
