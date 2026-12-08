package skill

import "embed"

//go:embed SKILL.md
var files embed.FS

func Read() ([]byte, error) { return files.ReadFile("SKILL.md") }
