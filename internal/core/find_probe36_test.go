package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fork-only probe: logs what the tool answers, asserts nothing.
func TestFindProbe36(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Root")
	for _, n := range []string{"top.go", "top.ts", "src/y.ts", "src/x.go", "src/a/x.ts", "src/a/d.go", "src/.hid/h.ts", "srcQy.ts"} {
		p := filepath.Join(root, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	ask := func(label, pattern, path, workDir string) {
		in := map[string]any{"pattern": pattern}
		if path != "" {
			in["path"] = path
		}
		var opts []ToolOption
		if workDir != "" {
			opts = append(opts, WithWorkDir(workDir))
		}
		resp, err := NewFindTool(opts...).Run(context.Background(), call(t, in))
		out := strings.Join(strings.Fields(strings.ReplaceAll(strings.ReplaceAll(resp.Content, root+"/", ""), link+"/", "")), " ")
		t.Logf("PROBE %s %q -> %s err=%v", label, pattern, out, err)
	}
	for _, p := range []string{
		"{src/*.ts,*.go}", "{**/*.ts,**/*.go}", "**/*.{ts,go}", "src/*.{ts,go}", "src/**", "**/**/*.ts",
		"src/**.ts", "src/.hid/*.ts", "Src/*.ts", "src[!a]y.ts", "./src/*.ts", "src/", "**/src/**/*.ts",
	} {
		ask("dir", p, root, "")
	}
	for _, p := range []string{"*.go", "src/*.ts"} {
		ask("symlink-path", p, link, "")
		ask("symlink-workdir", p, "", link)
	}
	t.Chdir(root)
	for _, p := range []string{"*.go", "src/*.ts", "**/src/*.ts"} {
		ask("cwd-no-workdir", p, "", "")
	}
}
