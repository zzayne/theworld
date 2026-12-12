package gitdiff

import (
	"crypto/sha256"
	"fmt"
	"io"
)

// snapshotID binds a guide to the Git evidence read before analysis. Paths
// are sorted. Sessions, checkout location, display labels and the choice to
// include patches in the JSON have no bearing on the identity.
func snapshotID(s Snapshot) string {
	h := sha256.New()
	// Length-prefix raw strings so arbitrary path and patch bytes are safe.
	write := func(v string) {
		fmt.Fprintf(h, "%d:", len(v))
		io.WriteString(h, v)
	}
	o := s.Options
	switch {
	case o.Staged:
		write("staged")
	case o.Commit != "":
		write("commit")
	case o.Since != "" || o.Until != "" || o.Author != "":
		write("window")
		write(o.Since)
		write(o.Until)
		write(o.Author)
	case o.Base != "" || o.Head != "" || o.Commits != 0:
		write("range")
	default:
		write("working")
	}
	write(s.base)
	write(s.head)
	fmt.Fprintf(h, "%d:", len(s.Commits))
	for _, c := range s.Commits {
		write(c.Hash)
	}
	for _, f := range s.Files {
		write(f.Path)
		write(f.Status)
		fmt.Fprintf(h, "%d:%d:%t:%d:", f.Added, f.Deleted, f.Binary, f.untrackedMode)
		write(f.Diff)
		write(string(f.binaryDigest))
	}
	return fmt.Sprintf("v1:%x", h.Sum(nil))
}
