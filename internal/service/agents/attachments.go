package agents

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/KOPElan/mingyue/internal/store"
)

var safeInputExt = regexp.MustCompile(`^\.[a-zA-Z0-9]{1,12}$`)
var runInputName = regexp.MustCompile(`^\.inputs-([1-9][0-9]*)-[0-9]+$`)

// ReferenceOpener applies the same current access policy as File Manager.
type ReferenceOpener interface {
	OpenReference(context.Context, string) (*os.File, os.FileInfo, error)
}

func (m *Manager) SetReferenceOpener(opener ReferenceOpener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.references = opener
}

// OpenAgentReference rechecks access, size and content type every time. Never
// use a saved size, filename extension, or path from the client as permission.
func (m *Manager) OpenAgentReference(ctx context.Context, a *store.AgentAttachment) (*os.File, error) {
	m.mu.RLock()
	opener := m.references
	m.mu.RUnlock()
	if opener == nil || a.ReferencePath == "" {
		return nil, store.ErrAttachmentUnavailable
	}
	f, info, err := opener.OpenReference(ctx, a.ReferencePath)
	if err != nil {
		return nil, store.ErrAttachmentUnavailable
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > store.MaxAgentFileBytes {
		f.Close()
		return nil, store.ErrAttachmentUnavailable
	}
	var buf [512]byte
	n, err := f.ReadAt(buf[:min(int64(len(buf)), info.Size())], 0)
	if err != nil {
		f.Close()
		return nil, store.ErrAttachmentUnavailable
	}
	a.Filename, a.SizeBytes = filepath.Base(a.ReferencePath), info.Size()
	a.MimeType = http.DetectContentType(buf[:n])
	a.IsImage = store.IsPreviewImage(a.MimeType)
	return f, nil
}

// ResolveServerFiles validates the whole selection before creating a task or
// comment. Only metadata is persisted, never a staged copy of the contents.
func (m *Manager) ResolveServerFiles(ctx context.Context, paths []string) ([]store.AgentFileReference, error) {
	if len(paths) > 64 {
		return nil, store.ErrAttachmentUnavailable
	}
	var refs []store.AgentFileReference
	seen := make(map[string]bool)
	for _, path := range paths {
		if seen[path] {
			continue
		}
		seen[path] = true
		a := store.AgentAttachment{ReferencePath: path}
		f, err := m.OpenAgentReference(ctx, &a)
		if err != nil {
			return nil, err
		}
		f.Close()
		refs = append(refs, store.AgentFileReference{
			FileReference: store.FileReference{Path: path, Name: a.Filename, Size: a.SizeBytes},
			MimeType:      a.MimeType,
		})
	}
	return refs, nil
}

func (m *Manager) copyReference(ctx context.Context, a *store.AgentAttachment, dst io.Writer) error {
	src, err := m.OpenAgentReference(ctx, a)
	if err != nil {
		return err
	}
	defer src.Close()
	before, err := src.Stat()
	if err != nil {
		return err
	}
	n, err := io.Copy(dst, io.LimitReader(src, a.SizeBytes+1))
	if err != nil || n != a.SizeBytes {
		return store.ErrAttachmentUnavailable
	}
	// Fail closed if the file changed or the directory became inaccessible mid-copy.
	check, err := m.OpenAgentReference(ctx, a)
	if err != nil {
		return err
	}
	defer check.Close()
	after, err := check.Stat()
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) || after.Size() != n {
		return store.ErrAttachmentUnavailable
	}
	a.ReferencePath = ""
	return ctx.Err()
}

// Materialize a private, short-lived working set outside the project. A new
// directory for each run keeps changes by a CLI out of other tasks and notes.
func (m *Manager) prepareInputs(ctx context.Context, entryID int64, inputs []store.AgentAttachment) (func(), error) {
	noop := func() {}
	if len(inputs) == 0 {
		return noop, nil
	}
	root, err := filepath.Abs(m.runsDir)
	if err != nil {
		return noop, err
	}
	dir, err := os.MkdirTemp(root, fmt.Sprintf(".inputs-%d-", entryID))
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
		if a.IsReference {
			err = m.copyReference(ctx, &inputs[i], f)
		} else {
			err = m.store.CopyAgentInput(a, f)
		}
		cerr := f.Close()
		if err != nil || cerr != nil {
			return cleanup, store.ErrAttachmentUnavailable
		}
		inputs[i].StoragePath = dest
	}
	return cleanup, nil
}

// Called only during recovery, under the server's exclusive data directory
// lock. A name alone is not proof of ownership. Ignore legacy, unrelated and
// symlink entries and require an interrupted Agent reply in the database.
func (m *Manager) cleanInterruptedInputs(ctx context.Context) error {
	dirs, err := os.ReadDir(m.runsDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failures []error
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		match := runInputName.FindStringSubmatch(dir.Name())
		if match == nil {
			continue
		}
		id, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			continue
		}
		entry, err := m.store.GetAgentTaskEntry(ctx, id)
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if entry.Kind == store.AgentEntryKindAgentReply && entry.RunStatus == store.AgentRunStatusInterrupted {
			if err := os.RemoveAll(filepath.Join(m.runsDir, dir.Name())); err != nil {
				failures = append(failures, err)
			}
		}
	}
	return errors.Join(failures...)
}
