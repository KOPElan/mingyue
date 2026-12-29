package agents

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/KOPElan/mingyue/internal/store"
)

var safeInputExt = regexp.MustCompile(`^\.[a-zA-Z0-9]{1,12}$`)

// Materialize a private, short-lived working set outside the project. A new
// directory for each run keeps changes by a CLI out of other tasks and notes.
func (m *Manager) prepareInputs(ctx context.Context, inputs []store.AgentAttachment) (func(), error) {
	noop := func() {}
	if len(inputs) == 0 {
		return noop, nil
	}
	root, err := filepath.Abs(m.runsDir)
	if err != nil {
		return noop, err
	}
	dir, err := os.MkdirTemp(root, ".inputs-")
	if err != nil {
		return noop, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	for i, a := range inputs {
		if err := ctx.Err(); err != nil {
			return cleanup, err
		}
		ext := filepath.Ext(a.Filename)
		if !safeInputExt.MatchString(ext) {
			ext = ""
		}
		dest := filepath.Join(dir, fmt.Sprintf("%d%s", a.ID, ext))
		f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0400)
		if err != nil {
			return cleanup, err
		}
		err = m.store.CopyAgentInput(a, f)
		cerr := f.Close()
		if err != nil || cerr != nil {
			return cleanup, store.ErrAttachmentUnavailable
		}
		inputs[i].StoragePath = dest
	}
	return cleanup, nil
}
