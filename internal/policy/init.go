package policy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/zzayne/theworld/internal/gates"
	"github.com/zzayne/theworld/internal/gitdiff"
)

func Init(ctx context.Context, dir string, force bool) (string, error) {
	root, err := gitdiff.Root(ctx, dir)
	if err != nil {
		return "", err
	}
	cfg := struct {
		Gates []gates.Gate `json:"gates"`
		gitdiff.Policy
	}{gates.Defaults(root), gitdiff.Policy{IgnorePaths: []string{}, MaxFiles: 15, MaxLines: 600}}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	dest := filepath.Join(root, ".theworld.json")
	tmp, err := os.CreateTemp(root, ".theworld-init-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if force {
		err = os.Rename(tmp.Name(), dest)
	} else {
		err = os.Link(tmp.Name(), dest)
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}
