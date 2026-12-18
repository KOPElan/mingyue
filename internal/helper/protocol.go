package helper

import "encoding/json"

const (
	ErrCodeFeatureLocked    = "FEATURE_LOCKED"
	ErrCodeMethodNotAllowed = "METHOD_NOT_ALLOWED"
	ErrCodeInvalidParams    = "INVALID_PARAMS"
	ErrCodeExecutionFailed  = "EXECUTION_FAILED"
)

// Request is a strongly-typed JSON-RPC message sent over the local UNIX socket
// from unprivileged mingyue-server to privileged mingyue-helper.
type Request struct {
	ID     string          `json:"id"`
	Actor  string          `json:"actor"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

// Response is returned by mingyue-helper over the local UNIX socket.
type Response struct {
	ID        string          `json:"id"`
	OK        bool            `json:"ok"`
	Result    json.RawMessage `json:"result,omitempty"`
	ErrorCode string          `json:"error_code,omitempty"`
	Error     string          `json:"error,omitempty"`
}

// PingResult reports the privileged helper's liveness and effective UID.
type PingResult struct {
	Alive   bool   `json:"alive"`
	Version string `json:"version"`
	EUID    int    `json:"euid"`
	PID     int    `json:"pid"`
}
