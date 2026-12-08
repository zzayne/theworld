package gitdiff

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type HistoryCommit struct {
	Commit
	ShortHash                    string
	FilesChanged, Added, Deleted int
}
type RepoHistory struct {
	RepoName, Branch, DefaultBranch string
	Authors                         []string
	Commits                         []HistoryCommit
}

var shortStat = regexp.MustCompile(`([0-9]+) (file|insertion|deletion)`)

func History(ctx context.Context, dir string, limit int) (RepoHistory, error) {
	h := RepoHistory{Authors: []string{}, Commits: []HistoryCommit{}}
	root, err := Root(ctx, dir)
	if err != nil {
		return h, err
	}
	h.RepoName = filepath.Base(root)
	run := func(args ...string) (string, error) { return git(ctx, root, args...) }
	branch, err := run("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		branch, err = run("rev-parse", "--short", "HEAD")
		if err != nil {
			return h, err
		}
	}
	h.Branch = strings.TrimSpace(branch)
	for _, name := range []string{"main", "master"} {
		if _, err := run("show-ref", "--verify", "--quiet", "refs/heads/"+name); err == nil {
			h.DefaultBranch = name
			break
		}
	}
	if limit <= 0 {
		limit = 40
	}
	log, err := run("log", fmt.Sprintf("--max-count=%d", limit), "--no-show-signature", "--shortstat", "--diff-merges=first-parent", "--format=%x00%H%x00%h%x00%s%x00%an%x00%aI%x00%b%x00", "HEAD", "--")
	if err != nil {
		if _, e := run("rev-parse", "--verify", "HEAD"); e != nil {
			return h, nil
		}
		return h, err
	}
	fields := strings.Split(log, "\x00")[1:]
	freq := map[string]int{}
	for len(fields) >= 7 {
		c := HistoryCommit{Commit: Commit{Hash: fields[0], Subject: fields[2], Author: fields[3], Date: fields[4], Body: fields[5]}, ShortHash: fields[1]}
		for _, m := range shortStat.FindAllStringSubmatch(fields[6], -1) {
			n, _ := strconv.Atoi(m[1])
			switch m[2] {
			case "file":
				c.FilesChanged = n
			case "insertion":
				c.Added = n
			case "deletion":
				c.Deleted = n
			}
		}
		h.Commits = append(h.Commits, c)
		freq[c.Author]++
		fields = fields[7:]
	}
	for author := range freq {
		h.Authors = append(h.Authors, author)
	}
	sort.Slice(h.Authors, func(i, j int) bool {
		a, b := h.Authors[i], h.Authors[j]
		if freq[a] == freq[b] {
			return a < b
		}
		return freq[a] > freq[b]
	})
	if len(h.Authors) > 15 {
		h.Authors = h.Authors[:15]
	}
	return h, nil
}
