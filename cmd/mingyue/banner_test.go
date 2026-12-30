package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/KOPElan/mingyue/internal/config"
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
	old := config.Version
	t.Cleanup(func() { config.Version = old })
	for _, version := range []string{"1.3.0", "v1.3.0-dev.4", "1.3.0-dev.4+local.preview"} {
		config.Version = version
		want := "MingYue v" + strings.TrimPrefix(version, "v")
		banner := moonText(productName())
		if !strings.HasSuffix(banner, "\n\n"+strings.Repeat(" ", max(0, (28-len(want))/2))+want+"\n") {
			t.Fatalf("unexpected logo for %s: %q", version, banner)
		}
	}
	if !strings.Contains(moon, "*") || strings.ContainsAny(moon, ">_") {
		t.Fatalf("unexpected moon: %q", moon)
	}
	for _, r := range moon {
		if r != '\n' && (r < 32 || r > 126) {
			t.Fatalf("non-printable or non-ASCII character %q", r)
		}
	}
}
