package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		args     []string
		wantCode int
		wantOut  string
	}{
		{nil, 0, "Usage:"},
		{[]string{"help"}, 0, "Usage:"},
		{[]string{"version"}, 0, "dev"},
		{[]string{"status"}, 0, "1. Discovery"},
		{[]string{"scan"}, 2, ""},
	}
	for _, tt := range tests {
		var out, errOut bytes.Buffer
		code := run(tt.args, &out, &errOut)
		if code != tt.wantCode {
			t.Errorf("run(%v): exit code %d, want %d", tt.args, code, tt.wantCode)
		}
		if !strings.Contains(out.String(), tt.wantOut) {
			t.Errorf("run(%v): output %q does not contain %q", tt.args, out.String(), tt.wantOut)
		}
	}
}

func TestStatusShowsPlanned(t *testing.T) {
	var out, errOut bytes.Buffer
	run([]string{"status"}, &out, &errOut)
	if got := strings.Count(out.String(), "planned"); got != 4 {
		t.Errorf("expected all 4 modules marked planned, got %d:\n%s", got, out.String())
	}
}
