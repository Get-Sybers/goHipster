package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	var buf bytes.Buffer
	if got, want := run(&buf), 0; got != want {
		t.Fatalf("run() = %d, want %d", got, want)
	}
	if !strings.HasPrefix(buf.String(), "goHipster:") {
		t.Errorf("run() wrote %q, want a goHipster: banner", buf.String())
	}
}
