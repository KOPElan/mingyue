package store

// FileReference identifies a live path, never an owned attachment. Name and
// Size describe the selection only and must not authorize or bound a read.
type FileReference struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}
