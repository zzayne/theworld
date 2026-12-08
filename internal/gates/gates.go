// Package gates executes explicitly requested project checks without a shell.
package gates

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Gate struct {
	Name    string   `json:"name"`
	Command []string `json:"command"`
}
type Result struct{ Name, Status, Log string }
type tail []byte

func (t *tail) Write(b []byte) (int, error) {
	n := len(b)
	if n >= 8192 {
		*t = append((*t)[:0], b[n-8192:]...)
	} else {
		*t = append(*t, b...)
		if len(*t) > 8192 {
			*t = (*t)[len(*t)-8192:]
		}
	}
	return n, nil
}
func Detect(dir string) ([]Gate, error) {
	b, e := os.ReadFile(filepath.Join(dir, ".theworld.json"))
	if e == nil {
		var c struct{ Gates []Gate }
		if e = json.Unmarshal(b, &c); e != nil {
			return nil, e
		}
		for _, g := range c.Gates {
			if g.Name == "" || len(g.Command) == 0 {
				return nil, fmt.Errorf("gate requires name and command")
			}
		}
		if c.Gates != nil {
			return c.Gates, nil
		}
		return Defaults(dir), nil
	}
	if !os.IsNotExist(e) {
		return nil, e
	}
	return Defaults(dir), nil
}
func Defaults(dir string) []Gate {
	out := []Gate{}
	for _, v := range []struct {
		file string
		cmd  []string
	}{{"go.mod", []string{"go", "test", "./..."}}, {"package.json", []string{"npm", "test"}}, {"pyproject.toml", []string{"python3", "-m", "pytest"}}, {"Cargo.toml", []string{"cargo", "test"}}} {
		if _, e := os.Stat(filepath.Join(dir, v.file)); e == nil {
			out = append(out, Gate{v.cmd[0], v.cmd})
		}
	}
	return out
}
func Run(ctx context.Context, dir string) ([]Result, error) {
	gs, e := Detect(dir)
	if e != nil {
		return nil, e
	}
	out := []Result{}
	for _, g := range gs {
		c, cancel := context.WithTimeout(ctx, 2*time.Minute)
		cmd := exec.CommandContext(c, g.Command[0], g.Command[1:]...)
		isolate(cmd)
		cmd.Dir = dir
		cmd.WaitDelay = time.Second
		var t tail
		cmd.Stdout = &t
		cmd.Stderr = &t
		s := "passed"
		if e := cmd.Run(); e != nil {
			s = "failed"
			fmt.Fprintf(&t, "\n%v", e)
		}
		if c.Err() != nil {
			s = c.Err().Error()
		}
		cancel()
		out = append(out, Result{g.Name, s, string(t)})
	}
	return out, nil
}
