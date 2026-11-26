package tui

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// newTestScreen returns an initialized screen of cols×rows over a mock terminal.
func newTestScreen(t *testing.T, cols, rows int, opts ...tcell.TerminfoScreenOption) (tcell.Screen, vt.MockTerm) {
	t.Helper()
	mt := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(cols), Y: vt.Row(rows)})
	s, err := tcell.NewTerminfoScreenFromTty(mt, opts...)
	if err != nil {
		t.Fatalf("new screen: %v", err)
	}
	if err := s.Init(); err != nil {
		t.Fatalf("init screen: %v", err)
	}
	t.Cleanup(s.Fini)
	return s, mt
}
