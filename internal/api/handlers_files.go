package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/store"
)

type FileRootsOutput struct {
	Body struct {
		DefaultHome string               `json:"default_home"`
		QuickRoots  []files.QuickRoot    `json:"quick_roots"`
		Bookmarks   []store.FileBookmark `json:"bookmarks"`
		WebDAV      store.WebDAVSettings `json:"webdav"`
	}
}

type AddBookmarkInput struct {
	Body struct {
		Name string `json:"name,omitempty"`
		Path string `json:"path" minLength:"1"`
	}
}

type BookmarkOutput struct {
	Body store.FileBookmark
}

type DeleteBookmarkInput struct {
	ID int64 `path:"id"`
}

type WebDAVSettingsInput struct {
	Body store.WebDAVSettings
}

type WebDAVSettingsOutput struct {
	Body store.WebDAVSettings
}

type FileListInput struct {
	Path string `query:"path" doc:"目录绝对路径（留空则默认当前宿主用户主目录）"`
}

type FileListOutput struct {
	Body struct {
		Path    string            `json:"path"`
		Parent  string            `json:"parent"`
		Entries []files.FileEntry `json:"entries"`
	}
}

type FilePathQueryInput struct {
	Path string `query:"path" required:"true"`
}

type FileTextOutput struct {
	Body struct {
		Path    string `json:"path"`
		Size    int64  `json:"size"`
		Content string `json:"content"`
	}
}

type FileTextWriteInput struct {
	Body struct {
		Path    string `json:"path" minLength:"1"`
		Content string `json:"content"`
	}
}

type FileMkdirInput struct {
	Body struct {
		Path string `json:"path" minLength:"1"`
	}
}

type FileTransferInput struct {
	Body struct {
		Src string `json:"src" minLength:"1"`
		Dst string `json:"dst" minLength:"1"`
	}
}

type FileBatchDeleteInput struct {
	Body struct {
		Paths []string `json:"paths" minItems:"1"`
	}
}

type FileBatchDestInput struct {
	Body struct {
		Paths   []string `json:"paths" minItems:"1"`
		DestDir string   `json:"dest_dir" minLength:"1"`
	}
}

type FileBatchResultOutput struct {
	Body files.BatchResult
}

type FileArchiveCreateInput struct {
	Body struct {
		Paths    []string `json:"paths" minItems:"1"`
		DestPath string   `json:"dest_path" minLength:"1"`
		Format   string   `json:"format" default:"zip" enum:"zip,tar.gz"`
	}
}

type FileArchiveExtractInput struct {
	Body struct {
		ArchivePath string `json:"archive_path" minLength:"1"`
		DestDir     string `json:"dest_dir,omitempty"`
	}
}

type FileArchiveResultOutput struct {
	Body files.ArchiveResult
}

func (s *Server) registerFileRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createFileArchive",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/archive",
		Summary:     "将选中的文件与目录在线压缩为 .zip 或 .tar.gz 归档文件",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileArchiveCreateInput) (*FileArchiveResultOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		res, err := s.deps.FileManager.CreateArchive(in.Body.Paths, in.Body.DestPath, in.Body.Format)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &FileArchiveResultOutput{Body: *res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "extractFileArchive",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/extract",
		Summary:     "在线安全解压 .zip / .tar.gz / .tgz / .tar 归档（内置 Zip-Slip 防护）",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileArchiveExtractInput) (*FileArchiveResultOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		res, err := s.deps.FileManager.ExtractArchive(in.Body.ArchivePath, in.Body.DestDir)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &FileArchiveResultOutput{Body: *res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getFileRoots",
		Method:      http.MethodGet,
		Path:        "/api/v1/files/roots",
		Summary:     "获取默认主目录、快捷路径、目录收藏夹与内置 WebDAV 状态",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, _ *struct{}) (*FileRootsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		bookmarks, err := s.deps.Store.ListBookmarks(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取目录收藏夹失败")
		}
		davCfg, err := s.deps.Store.GetWebDAVSettings(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取 WebDAV 配置失败")
		}
		out := &FileRootsOutput{}
		out.Body.DefaultHome = s.deps.FileManager.DefaultHome()
		out.Body.QuickRoots = s.deps.FileManager.QuickRoots()
		out.Body.Bookmarks = bookmarks
		out.Body.WebDAV = davCfg
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "addFileBookmark",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/bookmarks",
		Summary:     "将常用目录添加到侧栏收藏夹",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *AddBookmarkInput) (*BookmarkOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		b, err := s.deps.Store.AddBookmark(ctx, in.Body.Name, in.Body.Path)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &BookmarkOutput{Body: *b}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteFileBookmark",
		Method:      http.MethodDelete,
		Path:        "/api/v1/files/bookmarks/{id}",
		Summary:     "移除目录收藏夹条目",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *DeleteBookmarkInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.Store.DeleteBookmark(ctx, in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("收藏条目不存在")
			}
			return nil, huma.Error500InternalServerError("删除失败")
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateWebDAVSettings",
		Method:      http.MethodPut,
		Path:        "/api/v1/files/webdav",
		Summary:     "启用/关闭内置零依赖 WebDAV (/dav) 并设置挂载根目录",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *WebDAVSettingsInput) (*WebDAVSettingsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		updated, err := s.deps.Store.UpdateWebDAVSettings(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &WebDAVSettingsOutput{Body: updated}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listFiles",
		Method:      http.MethodGet,
		Path:        "/api/v1/files/list",
		Summary:     "列出指定目录下的文件与子目录（目录优先排序）",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileListInput) (*FileListOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		resolved, entries, err := s.deps.FileManager.List(in.Path)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &FileListOutput{}
		out.Body.Path = resolved
		out.Body.Parent = files.ParentPath(resolved)
		out.Body.Entries = entries
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "readTextFile",
		Method:      http.MethodGet,
		Path:        "/api/v1/files/text",
		Summary:     "读取 UTF-8 文本或配置文件内容 (上限 2MB，告别 Base64 膨胀)",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FilePathQueryInput) (*FileTextOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		content, size, err := s.deps.FileManager.ReadText(in.Path)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &FileTextOutput{}
		out.Body.Path = in.Path
		out.Body.Size = size
		out.Body.Content = content
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "writeTextFile",
		Method:      http.MethodPut,
		Path:        "/api/v1/files/text",
		Summary:     "原子保存 UTF-8 文本或配置文件内容",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileTextWriteInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.FileManager.WriteText(in.Body.Path, in.Body.Content); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createDirectory",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/mkdir",
		Summary:     "创建新文件夹",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileMkdirInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if _, err := s.deps.FileManager.Mkdir(in.Body.Path); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "renameFile",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/rename",
		Summary:     "重命名或移动文件/目录",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileTransferInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.FileManager.Rename(in.Body.Src, in.Body.Dst); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "copyFile",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/copy",
		Summary:     "复制文件或递归复制目录",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileTransferInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.FileManager.Copy(in.Body.Src, in.Body.Dst); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteFile",
		Method:      http.MethodDelete,
		Path:        "/api/v1/files",
		Summary:     "删除文件或目录",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FilePathQueryInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.FileManager.Delete(in.Path); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "batchDeleteFiles",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/batch/delete",
		Summary:     "批量删除多个选中的文件或目录",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileBatchDeleteInput) (*FileBatchResultOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		res := s.deps.FileManager.BatchDelete(in.Body.Paths)
		return &FileBatchResultOutput{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "batchMoveFiles",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/batch/move",
		Summary:     "批量移动多个选中的文件或目录至目标文件夹",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileBatchDestInput) (*FileBatchResultOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		res, err := s.deps.FileManager.BatchMove(in.Body.Paths, in.Body.DestDir)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &FileBatchResultOutput{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "batchCopyFiles",
		Method:      http.MethodPost,
		Path:        "/api/v1/files/batch/copy",
		Summary:     "批量复制多个选中的文件或目录至目标文件夹",
		Tags:        []string{"Files"},
	}, func(ctx context.Context, in *FileBatchDestInput) (*FileBatchResultOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		res, err := s.deps.FileManager.BatchCopy(in.Body.Paths, in.Body.DestDir)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &FileBatchResultOutput{Body: res}, nil
	})
}

// handleBatchZipDownload streams selected files and directories directly as a ZIP attachment.
// Accepts either form-encoded `paths` (JSON array string for zero-RAM browser form downloads)
// or JSON body `{"paths":[...]}`.
func (s *Server) handleBatchZipDownload(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}

	var paths []string
	ct := r.Header.Get("Content-Type")
	if len(ct) >= 16 && ct[:16] == "application/json" {
		var body struct {
			Paths []string `json:"paths"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "无效的 JSON 请求")
			return
		}
		paths = body.Paths
	} else {
		if err := r.ParseForm(); err != nil {
			writeJSONError(w, http.StatusBadRequest, "无效的表单请求")
			return
		}
		raw := r.FormValue("paths")
		if raw != "" {
			if err := json.Unmarshal([]byte(raw), &paths); err != nil {
				writeJSONError(w, http.StatusBadRequest, "paths 参数必须是 JSON 数组")
				return
			}
		}
	}

	if len(paths) == 0 {
		writeJSONError(w, http.StatusBadRequest, "请至少选择一个文件或目录")
		return
	}

	zipName := fmt.Sprintf("mingyue-batch-%s.zip", time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": zipName,
	}))
	w.WriteHeader(http.StatusOK)
	_ = s.deps.FileManager.StreamZip(w, paths)
}

// handleStreamUpload streams multipart/form-data files directly to disk without buffering in RAM.
func (s *Server) handleStreamUpload(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	dir := r.URL.Query().Get("dir")
	mr, err := r.MultipartReader()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "无效的 multipart 上传请求: "+err.Error())
		return
	}

	uploaded := make([]*files.FileEntry, 0)
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "读取上传数据流中断: "+err.Error())
			return
		}
		if part.FileName() == "" {
			_ = part.Close()
			continue
		}
		entry, saveErr := s.deps.FileManager.SaveStream(dir, part.FileName(), part)
		_ = part.Close()
		if saveErr != nil {
			writeJSONError(w, http.StatusBadRequest, "保存文件失败: "+saveErr.Error())
			return
		}
		uploaded = append(uploaded, entry)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"uploaded": uploaded,
		"count":    len(uploaded),
	})
}

// handleRawFileStream serves any readable file via http.ServeContent (native HTTP Range support for video/audio!).
func (s *Server) handleRawFileStream(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	rawPath := r.URL.Query().Get("path")
	if rawPath == "" {
		writeJSONError(w, http.StatusBadRequest, "缺少 path 参数")
		return
	}
	target, err := s.deps.FileManager.NormalizePath(rawPath)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	f, err := os.Open(target)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "文件不存在或无读取权限")
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		writeJSONError(w, http.StatusBadRequest, "目标不是可读取的普通文件")
		return
	}

	serveUserFile(w, r, filepath.Base(target), r.URL.Query().Get("download") == "1", f, info.ModTime())
}

// handleFileThumbnail serves a disk-cached 240px JPEG thumbnail for images (falling back to original file).
func (s *Server) handleFileThumbnail(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	rawPath := r.URL.Query().Get("path")
	if rawPath == "" {
		writeJSONError(w, http.StatusBadRequest, "缺少 path 参数")
		return
	}
	cacheDir := filepath.Join(s.deps.Paths.DataDir, "thumb-cache")
	thumbPath, ok, err := s.deps.FileManager.GetOrCreateThumbnail(rawPath, cacheDir)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	if ok && thumbPath != "" {
		f, err := os.Open(thumbPath)
		if err == nil {
			defer f.Close()
			if info, err := f.Stat(); err == nil {
				w.Header().Set("Content-Type", "image/jpeg")
				http.ServeContent(w, r, filepath.Base(thumbPath), info.ModTime(), f)
				return
			}
		}
	}
	// Fallback to original image (e.g. webp / small / unsupported).
	s.handleRawFileStream(w, r)
}

func writeJSONError(w http.ResponseWriter, code int, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": code,
		"detail": fmt.Sprintf("%s", detail),
	})
}
