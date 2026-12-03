// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import "testing"

func TestRepoKind(t *testing.T) {
	cases := []struct {
		backup, repo, kind string
		off                bool
	}{
		{"", "", "", true},
		{"true", "none", "", true},
		{"false", "s3", "", true},
		{"", "NFS", "nfs", false},
		{"true", "s3", "s3", false},
	}
	for _, c := range cases {
		kind, off, err := repoKind(c.backup, c.repo)
		if err != nil || kind != c.kind || off != c.off {
			t.Fatalf("repoKind(%q, %q) = %q, %v, %v", c.backup, c.repo, kind, off, err)
		}
	}
	for _, c := range [][2]string{{"", "fs"}, {"yes", "s3"}} {
		if _, _, err := repoKind(c[0], c[1]); err == nil {
			t.Fatalf("repoKind(%q, %q) should fail", c[0], c[1])
		}
	}
}
