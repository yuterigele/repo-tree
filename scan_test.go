package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanRepoFiltersAndCounts(t *testing.T) {
	dir := t.TempDir()

	writeFile := func(rel string, content []byte) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Valid source files
	writeFile("cmd/main.go", []byte("package main\n// TODO: add flag\n// todo: cleanup\n"))
	writeFile("internal/app.go", []byte("package internal\n// FIXME: handle err\n// HACK: quick patch\n// XXX: revisit\n"))
	writeFile("web/index.ts", []byte("export const a = 1;\n"))
	writeFile("README.md", []byte("# demo\n"))

	// Ignored directories
	writeFile(".git/config", []byte("// TODO: should ignore\n"))
	writeFile("node_modules/pkg/index.js", []byte("// FIXME: should ignore\n"))
	writeFile("vendor/lib/lib.go", []byte("// TODO: should ignore\n"))
	writeFile("dist/bundle.js", []byte("// HACK: should ignore\n"))
	writeFile("build/out.js", []byte("// XXX: should ignore\n"))
	writeFile("target/debug/app.rs", []byte("// TODO: should ignore\n"))
	writeFile(".venv/lib/a.py", []byte("# TODO: should ignore\n"))

	// Ignored lockfiles and binary extensions
	writeFile("Cargo.lock", []byte("# TODO: ignore\n"))
	writeFile("package-lock.json", []byte(`{"note":"TODO"}`))
	writeFile("assets/logo.png", []byte("\x89PNG\r\n\x1a\nTODO"))
	writeFile("assets/pic.svg", []byte("<svg><!-- TODO --></svg>"))

	// Binary content masquerading as text (contains null byte)
	writeFile("internal/blob.go", []byte("abc\x00TODO FIXME"))

	// Oversized file (>512KB): still counted as file, skipped for marker scan
	big := append([]byte("// TODO: skip me\n"), bytes.Repeat([]byte("a"), 512*1024+64)...)
	writeFile("internal/big.go", big)

	data, err := scanRepo(dir)
	if err != nil {
		t.Fatalf("scanRepo failed: %v", err)
	}

	if data.Files != 6 {
		t.Fatalf("expected 6 valid files, got %d", data.Files)
	}
	if data.TODO != 2 {
		t.Fatalf("expected 2 TODOs, got %d", data.TODO)
	}
	if data.FIXME != 3 {
		t.Fatalf("expected 3 FIXME/HACK/XXX, got %d", data.FIXME)
	}
	if data.Langs["Go"] != 4 {
		t.Fatalf("expected 4 Go files, got %d (%v)", data.Langs["Go"], data.Langs)
	}
	if data.Langs["TypeScript"] != 1 {
		t.Fatalf("expected 1 TypeScript file, got %d", data.Langs["TypeScript"])
	}
	if data.Langs["Markdown"] != 1 {
		t.Fatalf("expected 1 Markdown file, got %d", data.Langs["Markdown"])
	}
	if len(data.TopDirs) == 0 || data.TopDirs[0].Name != "internal" || data.TopDirs[0].Files != 3 {
		t.Fatalf("unexpected TopDirs: %+v", data.TopDirs)
	}
	if data.TopDirs[0].Lang != "Go" {
		t.Fatalf("expected internal dominant lang Go, got %q", data.TopDirs[0].Lang)
	}
	if data.BranchSnow < 18 || data.BranchSnow > 92 {
		t.Fatalf("branchSnow out of range: %d", data.BranchSnow)
	}
}

func TestGetCommitCountGracefulOnNonGitDir(t *testing.T) {
	dir := t.TempDir()
	if got := getCommitCount(dir); got != 0 {
		t.Fatalf("expected 0 commits for non-git dir, got %d", got)
	}
}

func TestEstimateBranchSnowMonotonic(t *testing.T) {
	now := time.Now()
	fresh := estimateBranchSnow(now, []float64{0, 1, 2})
	old := estimateBranchSnow(now, []float64{300, 365, 400})
	if fresh >= old {
		t.Fatalf("expected fresh snow (%d) < old snow (%d)", fresh, old)
	}
}
