package integrate

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Split at statement boundaries, keeping multiline strings, arrays and inline
// tables together so header-like content inside values is never edited.
func statements(src string) ([]string, error) {
	var result []string
	start, depth := 0, 0
	var quote byte
	multi, comment := false, false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if comment {
			if c != '\n' {
				continue
			}
			comment = false
		}
		if quote != 0 {
			if c == '\\' && quote == '"' {
				i++
				continue
			}
			if c == quote {
				if !multi {
					quote = 0
				} else if strings.HasPrefix(src[i:], strings.Repeat(string(c), 3)) {
					i += 2
					for i+1 < len(src) && src[i+1] == c {
						i++
					}
					quote = 0
				}
			}
			continue
		}
		switch c {
		case '#':
			comment = true
		case '"', 39:
			quote = c
			multi = strings.HasPrefix(src[i:], strings.Repeat(string(c), 3))
			if multi {
				i += 2
			}
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case '\n':
			if depth == 0 {
				result = append(result, src[start:i+1])
				start = i + 1
			}
		}
		if depth < 0 {
			return nil, fmt.Errorf("unbalanced TOML")
		}
	}
	if depth != 0 || quote != 0 {
		return nil, fmt.Errorf("unfinished TOML statement")
	}
	if start < len(src) {
		result = append(result, src[start:])
	}
	return result, nil
}

// Read the dotted key before the assignment or table delimiter. Quoted
// segments can contain dots and can spell ordinary keys with Unicode escapes.
func keyPath(src string) ([]string, error) {
	var keys []string
	for {
		src = strings.TrimSpace(src)
		if len(src) == 0 {
			return nil, fmt.Errorf("missing TOML key")
		}
		var key string
		switch src[0] {
		case '"', 39:
			q := src[0]
			i := 1
			for ; i < len(src) && src[i] != q; i++ {
				if q == '"' && src[i] == '\\' {
					i++
				}
			}
			if i >= len(src) {
				return nil, fmt.Errorf("unfinished TOML key")
			}
			key = src[1:i]
			if q == '"' {
				v, e := strconv.Unquote(src[:i+1])
				if e != nil {
					return nil, e
				}
				key = v
			}
			src = src[i+1:]
		default:
			i := strings.IndexAny(src, ". \t=]")
			if i < 1 {
				return nil, fmt.Errorf("invalid TOML key")
			}
			key = src[:i]
			src = src[i:]
		}
		keys = append(keys, key)
		src = strings.TrimSpace(src)
		if !strings.HasPrefix(src, ".") {
			return keys, nil
		}
		src = src[1:]
	}
}

func mergeTOML(old []byte, binary string) ([]byte, error) {
	ss, e := statements(string(old))
	if e != nil {
		return nil, e
	}
	newline := "\n"
	if strings.Contains(string(old), "\r\n") {
		newline = "\r\n"
	}
	q, _ := json.Marshal(binary)
	entries := "command = " + string(q) + newline + "args = [\"mcp\"]" + newline
	var b strings.Builder
	found := false
	var section []string
	target := []string{"mcp_servers", "theworld"}
	for _, s := range ss {
		line := strings.TrimSpace(s)
		if line == "" || strings.HasPrefix(line, "#") {
			b.WriteString(s)
			continue
		}
		isHeader := strings.HasPrefix(line, "[")
		keys, err := keyPath(strings.TrimLeft(line, "["))
		if err != nil {
			return nil, err
		}
		if len(keys) > 0 && isHeader && slices.Equal(keys, target[:1]) && strings.HasPrefix(line, "[[") {
			return nil, fmt.Errorf("mcp_servers is an array of tables")
		}
		if isHeader {
			if len(keys) >= 3 && slices.Equal(keys[:2], target) && (keys[2] == "args" || keys[2] == "command") {
				return nil, fmt.Errorf("theworld command or args is a table")
			}
			section = keys
			if slices.Equal(section, target) {
				if found || strings.HasPrefix(line, "[[") {
					return nil, fmt.Errorf("conflicting theworld table")
				}
				found = true
				b.WriteString(strings.TrimRight(s, "\r\n") + newline + entries)
				continue
			}
		} else {
			path := append(slices.Clone(section), keys...)
			if slices.Equal(section, target) && len(keys) == 1 && (keys[0] == "command" || keys[0] == "args") {
				continue
			}
			if len(path) > 3 && slices.Equal(path[:2], target) && (path[2] == "command" || path[2] == "args") {
				return nil, fmt.Errorf("theworld command or args has nested keys")
			}
			if slices.Equal(path, target[:1]) || len(path) >= 2 && slices.Equal(path[:2], target) && len(section) < 2 {
				return nil, fmt.Errorf("cannot merge inline or dotted theworld configuration")
			}
		}
		b.WriteString(s)
	}
	if !found {
		if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
			b.WriteString(newline)
		}
		b.WriteString("[mcp_servers.theworld]" + newline + entries)
	}
	return []byte(b.String()), nil
}
