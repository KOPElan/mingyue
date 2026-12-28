package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestMoonHelpRedirected(t *testing.T) {
	root := &cobra.Command{Use: "mingyue", Short: "Test help"}
	var output bytes.Buffer
	root.SetOut(&output)
	withMoonHelp(root)
	if err := root.Help(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Test help") || strings.ContainsAny(output.String(), "*\x1b") {
		t.Fatalf("unexpected redirected help: %q", output.String())
	}
}

func TestMoonText(t *testing.T) {
	if !strings.HasSuffix(strings.TrimSpace(moon), "MingYue") || strings.ContainsAny(moon, ">_") {
		t.Fatalf("unexpected logo: %q", moon)
	}
	for _, r := range moon {
		if r != '\n' && (r < 32 || r > 126) {
			t.Fatalf("non-printable or non-ASCII character %q", r)
		}
	}
}
