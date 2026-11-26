package tui

import (
	"strings"
	"testing"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestCheckEnvironment(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string // substring; empty means nil error
	}{
		{"NO_COLOR set", map[string]string{"NO_COLOR": "1", "TERM": "xterm-256color"}, "NO_COLOR"},
		{"NO_COLOR empty", map[string]string{"NO_COLOR": "", "TERM": "xterm-256color"}, ""},
		{"TERM dumb", map[string]string{"TERM": "dumb"}, "TERM"},
		{"TERM xterm-256color", map[string]string{"TERM": "xterm-256color"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckEnvironment(envOf(tc.env))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("got %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got %v, want error naming %s", err, tc.wantErr)
			}
		})
	}
}
