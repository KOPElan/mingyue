package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/KOPElan/mingyue/internal/store"
	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
)

type listNotesInput struct {
	Archived bool   `query:"archived"`
	Query    string `query:"q" maxLength:"256"`
}
type listNotesOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		Notes []store.NoteSummary `json:"notes"`
	}
}

type noteID struct {
	ID string `path:"id" pattern:"^[a-f0-9]{32}$"`
}
type saveNoteInput struct {
	ID   string `path:"id" pattern:"^[a-f0-9]{32}$"`
	Body store.NoteInput
}
type deleteNoteInput struct {
	ID       string `path:"id" pattern:"^[a-f0-9]{32}$"`
	Revision int64  `query:"revision" minimum:"1" required:"true"`
}
type noteOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         *store.Note
}
type saveNoteOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         store.NoteSummary
}

func noteError(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return huma.Error404NotFound("备忘录不存在")
	case errors.Is(err, store.ErrInvalidNote):
		return huma.Error422UnprocessableEntity("备忘录内容或附件无效")
	case errors.Is(err, store.ErrNoteConflict):
		return huma.Error409Conflict("备忘录已更改，请先载入最新内容")
	default:
		return huma.Error500InternalServerError("备忘录读写失败")
	}
}

func (s *Server) registerNoteRoutes() {
	const base = "/api/v1/notes"
	tags := []string{"Notes"}
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listNotes", Method: http.MethodGet, Path: base, Summary: "搜索备忘录", Tags: tags,
	}, func(ctx context.Context, in *listNotesInput) (*listNotesOutput, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		out := &listNotesOutput{CacheControl: "private, no-store"}
		out.Body.Notes, err = s.deps.Store.ListNotes(ctx, user.ID, in.Archived, strings.TrimSpace(in.Query))
		if err != nil {
			return nil, noteError(err)
		}
		return out, nil
	})
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getNote", Method: http.MethodGet, Path: base + "/{id}", Summary: "打开备忘录", Tags: tags,
	}, func(ctx context.Context, in *noteID) (*noteOutput, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		n, err := s.deps.Store.GetNote(ctx, user.ID, in.ID)
		if err != nil {
			return nil, noteError(err)
		}
		return &noteOutput{Body: n, CacheControl: "private, no-store"}, nil
	})
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "saveNote", Method: http.MethodPut, Path: base + "/{id}", Summary: "保存备忘录，首次保存时版本号为 0", Tags: tags, MaxBodyBytes: 2 << 20,
	}, func(ctx context.Context, in *saveNoteInput) (*saveNoteOutput, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.resolveNoteReferences(ctx, user.ID, in); err != nil {
			return nil, err
		}
		row, err := s.deps.Store.SaveNote(ctx, user.ID, in.ID, in.Body)
		if err != nil {
			return nil, noteError(err)
		}
		return &saveNoteOutput{Body: row, CacheControl: "private, no-store"}, nil
	})
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteNote", Method: http.MethodDelete, Path: base + "/{id}", Summary: "删除备忘录及其附件", Tags: tags, DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *deleteNoteInput) (*struct{}, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.deps.Store.DeleteNote(ctx, user.ID, in.ID, in.Revision); err != nil {
			return nil, noteError(err)
		}
		return nil, nil
	})
}

// Only new paths need to be opened. A missing file must not prevent editing a
// saved note, and a client cannot relabel a reference by changing its metadata.
func (s *Server) resolveNoteReferences(ctx context.Context, owner int64, in *saveNoteInput) error {
	var saved map[string]*store.FileReference
	seen := make(map[string]bool)
	for i := range in.Body.Blocks {
		block := &in.Body.Blocks[i]
		if block.Kind != "reference" || block.Reference == nil {
			continue
		}
		p := block.Reference.Path
		if seen[p] || len(seen) >= store.MaxNoteReferences {
			return noteError(store.ErrInvalidNote)
		}
		seen[p] = true
		if saved == nil {
			saved = make(map[string]*store.FileReference)
			// Include revision zero retries after a lost creation response.
			note, err := s.deps.Store.GetNote(ctx, owner, in.ID)
			if err != nil && !errors.Is(err, store.ErrNotFound) {
				return noteError(err)
			}
			if note != nil {
				for _, old := range note.Blocks {
					if old.Reference != nil {
						saved[old.Reference.Path] = old.Reference
					}
				}
			}
		}
		if old := saved[p]; old != nil {
			block.Reference = old
			continue
		}
		f, info, err := s.deps.FileManager.OpenReference(ctx, p)
		if err != nil {
			return huma.Error422UnprocessableEntity("引用的服务器文件不可用，请重新选择")
		}
		f.Close()
		block.Reference = &store.FileReference{Path: p, Name: filepath.Base(p), Size: info.Size()}
	}
	return nil
}

// Bind the URL to the saved revision. A stale tab must never download another
// file after lines are inserted, removed or reordered. Never take a raw path.
func (s *Server) handleNoteReference(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	user := userFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	index, err := strconv.Atoi(chi.URLParam(r, "index"))
	revision, revErr := strconv.ParseInt(r.URL.Query().Get("revision"), 10, 64)
	if err != nil || revErr != nil || index < 0 || revision < 1 {
		http.NotFound(w, r)
		return
	}
	note, err := s.deps.Store.GetNote(r.Context(), user.ID, chi.URLParam(r, "id"))
	if err != nil || note.Revision != revision || index >= len(note.Blocks) {
		http.NotFound(w, r)
		return
	}
	block := note.Blocks[index]
	if block.Kind != "reference" || block.Reference == nil {
		http.NotFound(w, r)
		return
	}
	file, _, err := s.deps.FileManager.OpenReference(r.Context(), block.Reference.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	serveUserFile(w, r, filepath.Base(block.Reference.Path), true, file, time.Time{})
}

func (s *Server) handleNoteUpload(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, store.MaxNoteFileBytes+(64<<10))
	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Invalid multipart request", http.StatusBadRequest)
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" {
		http.Error(w, "Expected a file", http.StatusBadRequest)
		return
	}
	defer part.Close()
	name := path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
	if name == "." || name == ".." || name == "/" || strings.TrimSpace(name) == "" || len(name) > 512 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}
	data, err := io.ReadAll(io.LimitReader(part, store.MaxNoteFileBytes+1))
	if len(data) > store.MaxNoteFileBytes {
		http.Error(w, "File too large", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil || len(data) == 0 {
		http.Error(w, "Invalid file", http.StatusBadRequest)
		return
	}
	// Ignore the browser's MIME claim. Only known raster images can render inline.
	file, err := s.deps.Store.StageNoteFile(r.Context(), user.ID, name, http.DetectContentType(data), data)
	if err != nil {
		http.Error(w, "Upload failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(file)
}

func (s *Server) handleNoteDownload(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	file, data, err := s.deps.Store.ReadNoteFile(r.Context(), user.ID, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	disposition, contentType := "attachment", "application/octet-stream"
	if r.URL.Query().Get("preview") == "1" {
		switch file.MediaType {
		case "image/jpeg", "image/png", "image/gif", "image/webp":
			disposition, contentType = "inline", file.MediaType
		}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": file.Name}))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(w, r, file.Name, time.Time{}, bytes.NewReader(data))
}
