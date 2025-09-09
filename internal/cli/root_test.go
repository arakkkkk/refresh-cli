package cli

import (
    "bytes"
    "strings"
    "testing"
)

func TestHelpShownWhenNoArgs(t *testing.T) {
    var out, err bytes.Buffer
    code := Run(&out, &err, []string{})
    if code != 0 {
        t.Fatalf("expected 0, got %d", code)
    }
    if !strings.Contains(out.String(), "Usage:") {
        t.Fatalf("help output not shown: %s", out.String())
    }
}

func TestUnknownCommand(t *testing.T) {
    var out, err bytes.Buffer
    code := Run(&out, &err, []string{"unknown-cmd"})
    if code == 0 {
        t.Fatalf("expected non-zero exit")
    }
    if !strings.Contains(err.String(), "unknown command") {
        t.Fatalf("unexpected stderr: %s", err.String())
    }
}

