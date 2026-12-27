package helper

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Client communicates with the local privileged mingyue-helper UNIX socket.
type Client struct {
	socketPath string
	timeout    time.Duration
}

// NewClient constructs a UNIX socket client pointing at socketPath.
func NewClient(socketPath string) *Client {
	return &Client{
		socketPath: socketPath,
		timeout:    5 * time.Second,
	}
}

// SocketPath returns the configured UNIX socket address.
func (c *Client) SocketPath() string {
	if c == nil {
		return ""
	}
	return c.socketPath
}

// Ping checks whether mingyue-helper is reachable (or wakes it via systemd socket activation).
func (c *Client) Ping(ctx context.Context) (*PingResult, error) {
	var out PingResult
	if err := c.Call(ctx, "system", "helper.ping", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// defaultCallTimeout returns the fallback per-RPC deadline when callers omit a context deadline.
func (c *Client) defaultCallTimeout(method string) time.Duration {
	switch method {
	case "docker.compose.deploy", "docker.compose.action", "docker.image.pull":
		return 10 * time.Minute
	case "docker.compose.delete", "docker.container.action", "docker.image.prune", "docker.image.remove":
		return 45 * time.Second
	case "docker.compose.prepare_dirs":
		return 15 * time.Second
	default:
		return c.timeout
	}
}

// Call invokes a whitelisted method on mingyue-helper and decodes the result into out.
func (c *Client) Call(ctx context.Context, actor, method string, params any, out any) error {
	if c == nil || c.socketPath == "" {
		return fmt.Errorf("helper socket not configured")
	}

	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return err
		}
		rawParams = b
	}

	conn, err := dialHelperEndpoint(ctx, c.socketPath, c.timeout)
	if err != nil {
		return err
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(c.defaultCallTimeout(method)))
	}

	req := Request{
		ID:     fmt.Sprintf("%d", time.Now().UnixNano()),
		Actor:  actor,
		Method: method,
		Params: rawParams,
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	if _, err := conn.Write(payload); err != nil {
		return err
	}

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return err
		}
		return fmt.Errorf("empty response from helper")
	}

	var resp Response
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return fmt.Errorf("decode helper response: %w", err)
	}
	if !resp.OK {
		return &RPCError{Code: resp.ErrorCode, Message: resp.Error}
	}
	if out != nil && len(resp.Result) > 0 {
		return json.Unmarshal(resp.Result, out)
	}
	return nil
}

// RPCError represents a structured denial or error returned by mingyue-helper.
type RPCError struct {
	Code    string
	Message string
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}
