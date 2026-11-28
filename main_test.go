package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		args       []string
		want       error
		wantStdout string
		wantStderr string
	}{
		{"the reference example passes", []string{"examples/ship-on-friday"}, nil, "", "every check passed"},
		{"-h prints usage and succeeds", []string{"-h"}, nil, "", "usage: rule-the-room"},
		{"-version prints a version", []string{"-version"}, nil, "unknown", ""},
		{"no folder is a usage error", nil, errUsage, "", "usage: rule-the-room"},
		{"two folders are a usage error", []string{"a", "b"}, errUsage, "", "usage: rule-the-room"},
		{"a bad flag is a usage error", []string{"-nope"}, errUsage, "", "-nope"},
		{"a missing folder is a usage error", []string{"does-not-exist"}, errUsage, "", "is not a folder"},
		{"a folder without deliverables fails", []string{"internal"}, errFailed, "missing file prompt.md", "checks failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			err := run(t.Context(), tt.args, &stdout, &stderr)
			if !errors.Is(err, tt.want) {
				t.Fatalf("run: got %v, want %v (stderr: %s)", err, tt.want, stderr.String())
			}
			if !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout %q does not contain %q", stdout.String(), tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr %q does not contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
