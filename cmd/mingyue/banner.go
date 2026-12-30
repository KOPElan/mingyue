package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/KOPElan/mingyue/internal/config"
)

//go:embed moon.txt
var moon string

func productName() string {
	return "MingYue v" + strings.TrimPrefix(config.Version, "v")
}

func moonText(caption string) string {
	if caption == "" {
		return moon
	}
	const width = 28 // Widest row in moon.txt.
	return moon + "\n" + strings.Repeat(" ", max(0, (width-len(caption))/2)) + caption + "\n"
}

// Keep redirected output, completion scripts and machine-readable commands clean.
func printMoon(w io.Writer, caption string) bool {
	f, ok := w.(*os.File)
	if !ok || !isatty.IsTerminal(f.Fd()) || os.Getenv("TERM") == "dumb" {
		return false
	}
	text := moonText(caption)
	if os.Getenv("NO_COLOR") != "" {
		fmt.Fprintln(w, text)
	} else {
		fmt.Fprintf(w, "\x1b[38;2;121;250;153m%s\x1b[0m\n", text)
	}
	return true
}

func withMoonHelp(root *cobra.Command) {
	help := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd == root {
			printMoon(cmd.OutOrStdout(), productName())
		}
		localizeHelp(cmd)
		help(cmd, args)
	})
}
