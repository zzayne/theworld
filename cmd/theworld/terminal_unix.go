//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func terminal(f *os.File) bool {
	st, err := f.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	cmd := exec.Command("stty", "-a")
	cmd.Stdin = f
	return cmd.Run() == nil
}
