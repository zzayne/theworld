// Package extmcp connects The World to user-configured external MCP servers
// (Streamable HTTP, legacy HTTP+SSE, and optional stdio) for fetching ticket context.
package extmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	DefaultTicketPattern = `\b[A-Z]{2,10}-\d+\b`
	DefaultTimeoutSec    = 15
	SecretMask           = "••••••••"
)

// Connector defines one external MCP server and how it maps ticket IDs to a tool call.
type Connector struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Enabled        bool              `json:"enabled"`
	Transport      string            `json:"transport"` // "http" (default, auto SSE fallback), "sse", "stdio"
	URL            string            `json:"url,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Command        string            `json:"command,omitempty"`
	Args           []string          `json:"args,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	TicketPattern  string            `json:"ticket_pattern,omitempty"`
	Tool           string            `json:"tool,omitempty"`
	Arguments      map[string]any    `json:"arguments,omitempty"`
	URLTemplate    string            `json:"url_template,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"`
	Scope          string            `json:"scope,omitempty"` // "global" | "repo" (read-only metadata)
}

// Config is the persisted connectors.json structure.
type Config struct {
	Connectors []Connector `json:"connectors"`
}

// GlobalConfigPath returns ~/.config/theworld/connectors.json (or $THEWORLD_CONNECTORS_FILE).
func GlobalConfigPath() (string, error) {
	if override := strings.TrimSpace(os.Getenv("THEWORLD_CONNECTORS_FILE")); override != "" {
		return override, nil
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "theworld", "connectors.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "theworld", "connectors.json"), nil
}

// RepoConfigPath returns <git-common-dir>/theworld/connectors.json for optional per-repo overrides.
func RepoConfigPath(ctx context.Context, dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", nil
	}
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return filepath.Join(strings.TrimSuffix(string(out), "\n"), "theworld", "connectors.json"), nil
}

func loadFile(path string) (Config, error) {
	if path == "" {
		return Config{}, nil
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

func saveFile(path string, cfg Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// Strip transient Scope metadata before writing.
	clean := Config{Connectors: make([]Connector, 0, len(cfg.Connectors))}
	for _, c := range cfg.Connectors {
		c.Scope = ""
		clean.Connectors = append(clean.Connectors, c)
	}
	data, err := json.MarshalIndent(clean, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, "connectors-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Load merges global connectors and optional repo-level connector overrides.
func Load(ctx context.Context, repoDir string) ([]Connector, error) {
	globalPath, err := GlobalConfigPath()
	if err != nil {
		return nil, err
	}
	gCfg, err := loadFile(globalPath)
	if err != nil {
		return nil, err
	}
	byID := map[string]int{}
	out := make([]Connector, 0, len(gCfg.Connectors))
	for _, c := range gCfg.Connectors {
		c = normalizeConnector(c)
		c.Scope = "global"
		byID[c.ID] = len(out)
		out = append(out, c)
	}
	if repoDir != "" {
		if repoPath, err := RepoConfigPath(ctx, repoDir); err == nil && repoPath != "" && repoPath != globalPath {
			rCfg, err := loadFile(repoPath)
			if err != nil {
				return nil, err
			}
			for _, c := range rCfg.Connectors {
				c = normalizeConnector(c)
				c.Scope = "repo"
				if idx, ok := byID[c.ID]; ok {
					out[idx] = c
				} else {
					byID[c.ID] = len(out)
					out = append(out, c)
				}
			}
		}
	}
	return out, nil
}

// Upsert saves or updates a connector in the global config file, preserving masked secrets.
func Upsert(c Connector) (Connector, error) {
	c = normalizeConnector(c)
	if err := Validate(c); err != nil {
		return c, err
	}
	path, err := GlobalConfigPath()
	if err != nil {
		return c, err
	}
	cfg, err := loadFile(path)
	if err != nil {
		return c, err
	}
	idx := -1
	for i, existing := range cfg.Connectors {
		if existing.ID == c.ID {
			idx = i
			c = preserveMaskedSecrets(c, existing)
			break
		}
	}
	if idx >= 0 {
		cfg.Connectors[idx] = c
	} else {
		cfg.Connectors = append(cfg.Connectors, c)
	}
	if err := saveFile(path, cfg); err != nil {
		return c, err
	}
	c.Scope = "global"
	return c, nil
}

// Delete removes a connector by ID from the global config file.
func Delete(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("connector id required")
	}
	path, err := GlobalConfigPath()
	if err != nil {
		return err
	}
	cfg, err := loadFile(path)
	if err != nil {
		return err
	}
	kept := make([]Connector, 0, len(cfg.Connectors))
	for _, c := range cfg.Connectors {
		if c.ID != id {
			kept = append(kept, c)
		}
	}
	cfg.Connectors = kept
	return saveFile(path, cfg)
}

// ResolveSecrets merges saved secret headers/env into a candidate connector (for UI test/discover calls).
func ResolveSecrets(ctx context.Context, repoDir string, c Connector) Connector {
	c = normalizeConnector(c)
	if c.ID == "" {
		return c
	}
	all, err := Load(ctx, repoDir)
	if err != nil {
		return c
	}
	for _, existing := range all {
		if existing.ID == c.ID {
			return preserveMaskedSecrets(c, existing)
		}
	}
	return c
}

func preserveMaskedSecrets(next, existing Connector) Connector {
	if len(next.Headers) > 0 && len(existing.Headers) > 0 {
		merged := make(map[string]string, len(next.Headers))
		for k, v := range next.Headers {
			if strings.Contains(v, SecretMask) {
				for key, old := range existing.Headers {
					if strings.EqualFold(k, key) {
						v = old
						break
					}
				}
			}
			merged[k] = v
		}
		next.Headers = merged
	}
	if len(next.Env) > 0 && len(existing.Env) > 0 {
		merged := make(map[string]string, len(next.Env))
		for k, v := range next.Env {
			if strings.Contains(v, SecretMask) {
				if old, ok := existing.Env[k]; ok {
					v = old
				}
			}
			merged[k] = v
		}
		next.Env = merged
	}
	return next
}

var nonSlugRe = regexp.MustCompile(`[^a-z0-9-]+`)

func normalizeConnector(c Connector) Connector {
	c.Name = strings.TrimSpace(c.Name)
	c.ID = strings.TrimSpace(c.ID)
	if c.ID == "" && c.Name != "" {
		slug := strings.Trim(nonSlugRe.ReplaceAllString(strings.ToLower(c.Name), "-"), "-")
		if slug == "" {
			slug = "mcp"
		}
		c.ID = slug
	}
	if c.Name == "" {
		c.Name = c.ID
	}
	c.Transport = strings.ToLower(strings.TrimSpace(c.Transport))
	if c.Transport == "" {
		if c.Command != "" && c.URL == "" {
			c.Transport = "stdio"
		} else {
			c.Transport = "http"
		}
	}
	c.URL = strings.TrimSpace(c.URL)
	c.Command = strings.TrimSpace(c.Command)
	c.Tool = strings.TrimSpace(c.Tool)
	c.TicketPattern = strings.TrimSpace(c.TicketPattern)
	c.URLTemplate = strings.TrimSpace(c.URLTemplate)
	if c.TimeoutSeconds <= 0 {
		c.TimeoutSeconds = DefaultTimeoutSec
	}
	if c.TimeoutSeconds > 120 {
		c.TimeoutSeconds = 120
	}
	return c
}

// Validate checks a connector definition before persisting or calling it.
func Validate(c Connector) error {
	if c.ID == "" {
		return fmt.Errorf("connector name or id is required")
	}
	switch c.Transport {
	case "http", "sse":
		if c.URL == "" || (!strings.HasPrefix(c.URL, "http://") && !strings.HasPrefix(c.URL, "https://")) {
			return fmt.Errorf("http/sse connector requires an http:// or https:// url")
		}
	case "stdio":
		if c.Command == "" {
			return fmt.Errorf("stdio connector requires a command")
		}
	default:
		return fmt.Errorf("unsupported transport %q (expected http, sse, or stdio)", c.Transport)
	}
	if c.TicketPattern != "" {
		if _, err := regexp.Compile(c.TicketPattern); err != nil {
			return fmt.Errorf("invalid ticket_pattern: %w", err)
		}
	}
	return nil
}

// EffectivePattern returns the connector's configured regex or the default ticket regex.
func (c Connector) EffectivePattern() string {
	if strings.TrimSpace(c.TicketPattern) != "" {
		return strings.TrimSpace(c.TicketPattern)
	}
	return DefaultTicketPattern
}

// MatchTickets extracts unique ticket IDs from text matching this connector's pattern.
func (c Connector) MatchTickets(text string) []string {
	re, err := regexp.Compile(c.EffectivePattern())
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range re.FindAllString(text, -1) {
		m = strings.TrimSpace(m)
		if m != "" && !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// MatchesTicket reports whether ticketID satisfies this connector's ticket pattern.
func (c Connector) MatchesTicket(ticketID string) bool {
	re, err := regexp.Compile(c.EffectivePattern())
	if err != nil {
		return false
	}
	return re.FindString(ticketID) == ticketID
}

// ExpandURL returns a web URL for the ticket if URLTemplate is configured.
func (c Connector) ExpandURL(ticketID string) string {
	if c.URLTemplate == "" {
		return ""
	}
	return strings.ReplaceAll(c.URLTemplate, "{{ticket}}", ticketID)
}

var envVarRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// ExpandEnv expands ${VAR} references from the process environment.
func ExpandEnv(s string) string {
	return envVarRe.ReplaceAllStringFunc(s, func(match string) string {
		name := match[2 : len(match)-1]
		if v, ok := os.LookupEnv(name); ok {
			return v
		}
		return match
	})
}

func isSecretKey(k string) bool {
	low := strings.ToLower(k)
	for _, needle := range []string{"auth", "token", "secret", "key", "cookie", "password", "passwd"} {
		if strings.Contains(low, needle) {
			return true
		}
	}
	return false
}

func maskValue(k, v string) string {
	if v == "" || envVarRe.MatchString(v) {
		return v
	}
	if !isSecretKey(k) {
		return v
	}
	if strings.HasPrefix(strings.ToLower(v), "bearer ") {
		return "Bearer " + SecretMask
	}
	return SecretMask
}

// Redacted returns a UI-safe copy of connectors with literal secret headers/env masked.
func Redacted(cs []Connector) []Connector {
	out := make([]Connector, len(cs))
	for i, c := range cs {
		cp := c
		if len(c.Headers) > 0 {
			cp.Headers = make(map[string]string, len(c.Headers))
			for k, v := range c.Headers {
				cp.Headers[k] = maskValue(k, v)
			}
		}
		if len(c.Env) > 0 {
			cp.Env = make(map[string]string, len(c.Env))
			for k, v := range c.Env {
				cp.Env[k] = maskValue(k, v)
			}
		}
		out[i] = cp
	}
	return out
}

// RenderArguments substitutes {{ticket}} across the connector's argument template.
func RenderArguments(tmpl map[string]any, ticketID string) map[string]any {
	if len(tmpl) == 0 {
		return map[string]any{"id": ticketID}
	}
	rendered := renderValue(tmpl, ticketID)
	if m, ok := rendered.(map[string]any); ok {
		return m
	}
	return map[string]any{"id": ticketID}
}

func renderValue(v any, ticketID string) any {
	switch x := v.(type) {
	case string:
		return strings.ReplaceAll(x, "{{ticket}}", ticketID)
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = renderValue(val, ticketID)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = renderValue(val, ticketID)
		}
		return out
	default:
		return v
	}
}
