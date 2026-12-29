package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

//go:embed moon.txt
var moon string

// Keep redirected output, completion scripts and machine-readable commands clean.
func printMoon(w io.Writer) {
	f, ok := w.(*os.File)
	if !ok || !isatty.IsTerminal(f.Fd()) || os.Getenv("TERM") == "dumb" {
		return
	}
	if os.Getenv("NO_COLOR") != "" {
		fmt.Fprintln(w, moon)
		return
	}
	fmt.Fprintf(w, "\x1b[38;2;121;250;153m%s\x1b[0m\n", moon)
}

func withMoonHelp(root *cobra.Command) {
	help := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd == root {
			printMoon(cmd.OutOrStdout())
		}
		localizeHelp(cmd)
		help(cmd, args)
	})
}
