package core

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// TestFindProbe is fork-only: it checks claims that the send head's test does not pin.
func TestFindProbe(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src", "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"n.ts", "].ts", "file+.ts", "filex.ts", `back\.ts`} {
		if err := os.WriteFile(filepath.Join(root, "src", n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("n.ts", filepath.Join(root, "src", "s.ts")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		pattern  string
		fd, find []string
	}{
		{"src/[^]].ts", []string{"src/n.ts"}, []string{"src/n.ts"}},
		{"src/[]].ts", []string{"src/].ts"}, []string{"src/].ts"}},
		{"src/[]n].ts", []string{"src/].ts", "src/n.ts"}, []string{"src/].ts", "src/n.ts"}},
		{`src/file\+.ts`, []string{"src/file+.ts"}, []string{"src/file+.ts"}},
		{`src/file\x.ts`, []string{"src/filex.ts"}, []string{"src/filex.ts"}},
		{`src/back\\.ts`, []string{`src/back\.ts`}, []string{`src/back\.ts`}},
		{"src/?.ts", []string{"src/].ts", "src/n.ts"}, []string{"src/].ts", "src/n.ts"}},
		// A symlink to a file: fd lists it only for a pattern without a directory.
		{"?.ts", []string{"src/].ts", "src/n.ts", "src/s.ts"}, []string{"src/].ts", "src/n.ts"}},
	} {
		t.Run("find/"+tc.pattern, func(t *testing.T) {
			resp, err := findWithFind(context.Background(), tc.pattern, root, 1000)
			if err != nil {
				t.Fatal(err)
			}
			if got := foundFiles(resp.Content, root); !slices.Equal(got, tc.find) {
				t.Errorf("got %q want %q", got, tc.find)
			}
		})
		t.Run("fd/"+tc.pattern, func(t *testing.T) {
			if _, err := exec.LookPath("fd"); err != nil {
				t.Skip("no fd")
			}
			resp, err := findWithFd(context.Background(), tc.pattern, root, 1000)
			if err != nil {
				t.Fatal(err)
			}
			if got := foundFiles(resp.Content, root); !slices.Equal(got, tc.fd) {
				t.Errorf("got %q want %q", got, tc.fd)
			}
		})
	}
}
