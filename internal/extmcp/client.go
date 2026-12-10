package extmcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	mcpProtocolVersion = "2025-06-18"
	maxResponseBytes   = 2 << 20
)

// ToolInfo describes an MCP tool exposed by an external server.
type ToolInfo struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"inputSchema,omitempty"`
}

// CallResult is the normalized output from MCP tools/call.
type CallResult struct {
	Text              string         `json:"text,omitempty"`
	StructuredContent map[string]any `json:"structured_content,omitempty"`
	IsError           bool           `json:"is_error,omitempty"`
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type session interface {
	call(ctx context.Context, method string, params any) (json.RawMessage, error)
	notify(ctx context.Context, method string, params any) error
	close() error
}

// Discover connects to an external MCP server and returns its advertised tools.
func Discover(ctx context.Context, c Connector) ([]ToolInfo, error) {
	c = normalizeConnector(c)
	if err := Validate(c); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.TimeoutSeconds)*time.Second)
	defer cancel()

	sess, err := openSession(ctx, c)
	if err != nil {
		return nil, err
	}
	defer sess.close()

	var all []ToolInfo
	cursor := ""
	for range 5 {
		var params any
		if cursor != "" {
			params = map[string]any{"cursor": cursor}
		} else {
			params = map[string]any{}
		}
		raw, err := sess.call(ctx, "tools/list", params)
		if err != nil {
			return nil, fmt.Errorf("tools/list: %w", err)
		}
		var page struct {
			Tools      []ToolInfo `json:"tools"`
			NextCursor string     `json:"nextCursor"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, fmt.Errorf("decode tools/list: %w", err)
		}
		all = append(all, page.Tools...)
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	return all, nil
}

// CallTool connects to an external MCP server and invokes the configured (or specified) tool.
func CallTool(ctx context.Context, c Connector, tool string, args map[string]any) (CallResult, error) {
	c = normalizeConnector(c)
	if err := Validate(c); err != nil {
		return CallResult{}, err
	}
	if tool == "" {
		tool = c.Tool
	}
	if tool == "" {
		return CallResult{}, fmt.Errorf("connector %q has no tool configured", c.Name)
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.TimeoutSeconds)*time.Second)
	defer cancel()

	sess, err := openSession(ctx, c)
	if err != nil {
		return CallResult{}, err
	}
	defer sess.close()

	raw, err := sess.call(ctx, "tools/call", map[string]any{
		"name":      tool,
		"arguments": args,
	})
	if err != nil {
		return CallResult{}, fmt.Errorf("tools/call %s: %w", tool, err)
	}
	var decoded struct {
		Content []struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			Resource *struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"resource"`
		} `json:"content"`
		StructuredContent map[string]any `json:"structuredContent"`
		IsError           bool           `json:"isError"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return CallResult{Text: strings.TrimSpace(string(raw))}, nil
	}
	var parts []string
	for _, item := range decoded.Content {
		if t := strings.TrimSpace(item.Text); t != "" {
			parts = append(parts, t)
		} else if item.Resource != nil && strings.TrimSpace(item.Resource.Text) != "" {
			parts = append(parts, strings.TrimSpace(item.Resource.Text))
		}
	}
	text := strings.Join(parts, "\n\n")
	if text == "" && len(decoded.StructuredContent) > 0 {
		if b, err := json.MarshalIndent(decoded.StructuredContent, "", "  "); err == nil {
			text = string(b)
		}
	}
	return CallResult{
		Text:              text,
		StructuredContent: decoded.StructuredContent,
		IsError:           decoded.IsError,
	}, nil
}

func openSession(ctx context.Context, c Connector) (session, error) {
	if c.Transport == "stdio" {
		s, err := newStdioSession(ctx, c)
		if err != nil {
			return nil, err
		}
		if err := handshake(ctx, s); err != nil {
			s.close()
			return nil, err
		}
		return s, nil
	}
	preferSSE := c.Transport == "sse" || strings.HasSuffix(strings.TrimRight(c.URL, "/"), "/sse")
	if preferSSE {
		s, err := newSSESession(ctx, c)
		if err == nil {
			if hErr := handshake(ctx, s); hErr == nil {
				return s, nil
			} else {
				s.close()
				if c.Transport == "sse" {
					return nil, hErr
				}
			}
		} else if c.Transport == "sse" {
			return nil, err
		}
	}
	hs := newStreamableHTTPSession(c)
	if err := handshake(ctx, hs); err != nil {
		var statusErr *httpStatusError
		if errors.As(err, &statusErr) && (statusErr.code == http.StatusMethodNotAllowed || statusErr.code == http.StatusNotFound) && !preferSSE {
			// Fall back to legacy HTTP+SSE transport.
			sse, sseErr := newSSESession(ctx, c)
			if sseErr != nil {
				return nil, fmt.Errorf("streamable HTTP failed (%v); SSE fallback failed (%v)", err, sseErr)
			}
			if hErr := handshake(ctx, sse); hErr != nil {
				sse.close()
				return nil, hErr
			}
			return sse, nil
		}
		return nil, err
	}
	return hs, nil
}

func handshake(ctx context.Context, s session) error {
	_, err := s.call(ctx, "initialize", map[string]any{
		"protocolVersion": mcpProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo": map[string]string{
			"name":    "theworld",
			"version": "0.1.0",
		},
	})
	if err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	_ = s.notify(ctx, "notifications/initialized", map[string]any{})
	return nil
}

type httpStatusError struct {
	code int
	body string
}

func (e *httpStatusError) Error() string {
	if e.body != "" {
		return fmt.Sprintf("HTTP %d: %s", e.code, e.body)
	}
	return fmt.Sprintf("HTTP %d", e.code)
}

func applyHeaders(req *http.Request, headers map[string]string) {
	for k, v := range headers {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		req.Header.Set(k, ExpandEnv(v))
	}
}

// ---------- Streamable HTTP MCP Session ----------

type streamableHTTPSession struct {
	url       string
	headers   map[string]string
	client    *http.Client
	sessionID string
	nextID    atomic.Int64
}

func newStreamableHTTPSession(c Connector) *streamableHTTPSession {
	return &streamableHTTPSession{
		url:     c.URL,
		headers: c.Headers,
		client:  &http.Client{},
	}
}

func (s *streamableHTTPSession) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := s.nextID.Add(1)
	payload, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	applyHeaders(req, s.headers)
	if s.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", s.sessionID)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if sid := strings.TrimSpace(resp.Header.Get("Mcp-Session-Id")); sid != "" {
		s.sessionID = sid
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, &httpStatusError{code: resp.StatusCode, body: strings.TrimSpace(string(snippet))}
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "text/event-stream") {
		return readSSEResponse(resp.Body, id)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, err
	}
	return decodeRPCResponse(body, id)
}

func (s *streamableHTTPSession) notify(ctx context.Context, method string, params any) error {
	payload, err := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: method, Params: params})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	applyHeaders(req, s.headers)
	if s.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", s.sessionID)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	return nil
}

func (s *streamableHTTPSession) close() error { return nil }

func decodeRPCResponse(data []byte, wantID int64) (json.RawMessage, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, fmt.Errorf("empty MCP response")
	}
	var msg rpcResponse
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("invalid JSON-RPC response: %w", err)
	}
	if msg.Error != nil {
		return nil, fmt.Errorf("MCP error %d: %s", msg.Error.Code, msg.Error.Message)
	}
	if !matchesID(msg.ID, wantID) {
		return nil, fmt.Errorf("unexpected JSON-RPC id %s", string(msg.ID))
	}
	return msg.Result, nil
}

func matchesID(raw json.RawMessage, want int64) bool {
	if len(raw) == 0 {
		return false
	}
	var n int64
	if json.Unmarshal(raw, &n) == nil {
		return n == want
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s == fmt.Sprintf("%d", want)
	}
	return false
}

func readSSEResponse(r io.Reader, wantID int64) (json.RawMessage, error) {
	var result json.RawMessage
	var found bool
	var rpcErr error
	err := scanSSE(io.LimitReader(r, maxResponseBytes), func(event, data string) bool {
		if data == "" || !strings.HasPrefix(strings.TrimSpace(data), "{") {
			return true
		}
		var msg rpcResponse
		if json.Unmarshal([]byte(data), &msg) != nil {
			return true
		}
		if !matchesID(msg.ID, wantID) {
			return true
		}
		if msg.Error != nil {
			rpcErr = fmt.Errorf("MCP error %d: %s", msg.Error.Code, msg.Error.Message)
		} else {
			result = msg.Result
		}
		found = true
		return false
	})
	if rpcErr != nil {
		return nil, rpcErr
	}
	if found {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("SSE stream closed without response for request %d", wantID)
}

func scanSSE(r io.Reader, onEvent func(event, data string) bool) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 16*1024), maxResponseBytes)
	var event string
	var dataLines []string
	dispatch := func() bool {
		if len(dataLines) == 0 {
			event = ""
			return true
		}
		ev := event
		data := strings.Join(dataLines, "\n")
		event = ""
		dataLines = dataLines[:0]
		return onEvent(ev, data)
	}
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if line == "" {
			if !dispatch() {
				return nil
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		val = strings.TrimPrefix(val, " ")
		switch field {
		case "event":
			event = val
		case "data":
			dataLines = append(dataLines, val)
		}
	}
	if len(dataLines) > 0 {
		dispatch()
	}
	return scanner.Err()
}

// ---------- Legacy HTTP+SSE MCP Session ----------

type sseSession struct {
	baseURL    string
	postURL    string
	headers    map[string]string
	client     *http.Client
	resp       *http.Response
	cancel     context.CancelFunc
	nextID     atomic.Int64
	mu         sync.Mutex
	waiters    map[int64]chan rpcResponse
	done       chan struct{}
	streamErr  error
}

func newSSESession(ctx context.Context, c Connector) (*sseSession, error) {
	streamCtx, cancel := context.WithCancel(ctx)
	req, err := http.NewRequestWithContext(streamCtx, http.MethodGet, c.URL, nil)
	if err != nil {
		cancel()
		return nil, err
	}
	req.Header.Set("Accept", "text/event-stream")
	applyHeaders(req, c.Headers)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		cancel()
		return nil, &httpStatusError{code: resp.StatusCode, body: strings.TrimSpace(string(snippet))}
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.Contains(ct, "text/event-stream") {
		resp.Body.Close()
		cancel()
		return nil, fmt.Errorf("expected text/event-stream, got %q", ct)
	}

	s := &sseSession{
		baseURL: c.URL,
		headers: c.Headers,
		client:  client,
		resp:    resp,
		cancel:  cancel,
		waiters: map[int64]chan rpcResponse{},
		done:    make(chan struct{}),
	}
	endpointCh := make(chan string, 1)
	go func() {
		defer close(s.done)
		err := scanSSE(resp.Body, func(event, data string) bool {
			trimmed := strings.TrimSpace(data)
			if trimmed == "" {
				return true
			}
			if event == "endpoint" || (!strings.HasPrefix(trimmed, "{") && s.postURL == "") {
				if resolved, err := resolveURL(s.baseURL, trimmed); err == nil {
					select {
					case endpointCh <- resolved:
					default:
					}
				}
				return true
			}
			var msg rpcResponse
			if json.Unmarshal([]byte(trimmed), &msg) != nil {
				return true
			}
			var id int64
			if json.Unmarshal(msg.ID, &id) != nil {
				return true
			}
			s.mu.Lock()
			ch := s.waiters[id]
			if ch != nil {
				delete(s.waiters, id)
			}
			s.mu.Unlock()
			if ch != nil {
				ch <- msg
			}
			return true
		})
		s.mu.Lock()
		s.streamErr = err
		s.mu.Unlock()
	}()

	select {
	case ep := <-endpointCh:
		s.postURL = ep
		return s, nil
	case <-s.done:
		s.close()
		return nil, fmt.Errorf("SSE stream ended before sending endpoint event")
	case <-ctx.Done():
		s.close()
		return nil, ctx.Err()
	}
}

func resolveURL(base, ref string) (string, error) {
	bu, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	ru, err := url.Parse(ref)
	if err != nil {
		return "", err
	}
	return bu.ResolveReference(ru).String(), nil
}

func (s *sseSession) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := s.nextID.Add(1)
	ch := make(chan rpcResponse, 1)
	s.mu.Lock()
	s.waiters[id] = ch
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.waiters, id)
		s.mu.Unlock()
	}()

	payload, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.postURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	applyHeaders(req, s.headers)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &httpStatusError{code: resp.StatusCode, body: strings.TrimSpace(string(body))}
	}
	// Some servers reply inline with JSON in addition to SSE.
	if res, err := decodeRPCResponse(body, id); err == nil {
		return res, nil
	}
	select {
	case msg := <-ch:
		if msg.Error != nil {
			return nil, fmt.Errorf("MCP error %d: %s", msg.Error.Code, msg.Error.Message)
		}
		return msg.Result, nil
	case <-s.done:
		s.mu.Lock()
		se := s.streamErr
		s.mu.Unlock()
		if se != nil {
			return nil, se
		}
		return nil, fmt.Errorf("SSE stream closed before response")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *sseSession) notify(ctx context.Context, method string, params any) error {
	payload, err := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: method, Params: params})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.postURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	applyHeaders(req, s.headers)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	return nil
}

func (s *sseSession) close() error {
	s.cancel()
	if s.resp != nil && s.resp.Body != nil {
		s.resp.Body.Close()
	}
	<-s.done
	return nil
}

// ---------- Stdio MCP Session ----------

type stdioSession struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	reader *bufio.Scanner
	nextID atomic.Int64
}

func newStdioSession(ctx context.Context, c Connector) (*stdioSession, error) {
	cmd := exec.CommandContext(ctx, c.Command, c.Args...)
	cmd.WaitDelay = time.Second
	if len(c.Env) > 0 {
		env := append([]string(nil), os.Environ()...)
		for k, v := range c.Env {
			env = append(env, k+"="+ExpandEnv(v))
		}
		cmd.Env = env
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		stdin.Close()
		return nil, err
	}
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 16*1024), maxResponseBytes)
	return &stdioSession{cmd: cmd, stdin: stdin, reader: sc}, nil
}

func (s *stdioSession) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := s.nextID.Add(1)
	b, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	if _, err := s.stdin.Write(append(b, '\n')); err != nil {
		return nil, err
	}
	for s.reader.Scan() {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		line := bytes.TrimSpace(s.reader.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var msg rpcResponse
		if json.Unmarshal(line, &msg) != nil {
			continue
		}
		if !matchesID(msg.ID, id) {
			continue
		}
		if msg.Error != nil {
			return nil, fmt.Errorf("MCP error %d: %s", msg.Error.Code, msg.Error.Message)
		}
		return msg.Result, nil
	}
	if err := s.reader.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("stdio MCP server exited before responding")
}

func (s *stdioSession) notify(_ context.Context, method string, params any) error {
	b, err := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: method, Params: params})
	if err != nil {
		return err
	}
	_, err = s.stdin.Write(append(b, '\n'))
	return err
}

func (s *stdioSession) close() error {
	if s.stdin != nil {
		s.stdin.Close()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
		_ = s.cmd.Wait()
	}
	return nil
}
