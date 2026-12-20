package main

import (
	"bufio"
	"bytes"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const maxScanFileSize = 512 * 1024

var ignoreDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
	"target":       true,
	".venv":        true,
	"__pycache__":  true,
	".idea":        true,
	".vscode":      true,
	".next":        true,
	"coverage":     true,
}

var binExts = map[string]bool{
	"png":   true,
	"jpg":   true,
	"jpeg":  true,
	"gif":   true,
	"svg":   true,
	"webp":  true,
	"ico":   true,
	"wasm":  true,
	"zip":   true,
	"tar":   true,
	"gz":    true,
	"pdf":   true,
	"exe":   true,
	"dll":   true,
	"so":    true,
	"dylib": true,
	"ttf":   true,
	"woff":  true,
	"woff2": true,
	"mp4":   true,
	"mp3":   true,
}

var (
	reTODO  = regexp.MustCompile(`(?i)\bTODO\b`)
	reFIXME = regexp.MustCompile(`(?i)\b(FIXME|HACK|XXX)\b`)
)

func extToLang(ext string) string {
	for _, d := range langDefs {
		for _, e := range d.Exts {
			if e == ext {
				return d.Key
			}
		}
	}
	return "Other"
}

func estimateBranchSnow(now time.Time, ages []float64) int {
	if len(ages) == 0 {
		return 36
	}
	sort.Float64s(ages)
	median := ages[len(ages)/2]
	if median < 0 {
		median = 0
	}
	// Smooth log curve: 0d -> ~20%, 30d -> ~42%, 180d -> ~65%, 365d -> ~75%, capped 18..92.
	ratio := math.Log1p(median/7.0) / math.Log1p(365.0/7.0)
	pct := 20.0 + ratio*58.0
	return clampInt(int(math.Round(pct)), 18, 92)
}

func scanRepo(root string) (RepoData, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return RepoData{}, err
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return RepoData{}, err
	}
	if !info.IsDir() {
		return RepoData{}, os.ErrInvalid
	}

	title := filepath.Base(absRoot)
	if title == "" || title == "." || title == string(filepath.Separator) {
		title = "repo-tree"
	}

	langCounts := make(map[string]int)
	dirCounts := make(map[string]int)
	dirLangCounts := make(map[string]map[string]int)

	var (
		validFiles int
		todoCount  int
		fixmeCount int
		ages       []float64
	)
	now := time.Now()

	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if path != absRoot && ignoreDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		base := d.Name()
		if strings.HasSuffix(base, ".lock") || base == "package-lock.json" {
			return nil
		}
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(base)), ".")
		if binExts[ext] {
			return nil
		}

		fi, err := d.Info()
		if err != nil || !fi.Mode().IsRegular() {
			return nil
		}

		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		parts := strings.Split(relSlash, "/")
		top := "(root)"
		if len(parts) > 1 {
			top = parts[0]
		}

		validFiles++
		langKey := extToLang(ext)
		langCounts[langKey]++
		dirCounts[top]++
		if dirLangCounts[top] == nil {
			dirLangCounts[top] = make(map[string]int)
		}
		dirLangCounts[top][langKey]++

		ageDays := now.Sub(fi.ModTime()).Hours() / 24.0
		if ageDays < 0 {
			ageDays = 0
		}
		ages = append(ages, ageDays)

		if fi.Size() <= maxScanFileSize {
			t, f := countMarkersInFile(path)
			todoCount += t
			fixmeCount += f
		}
		return nil
	})
	if err != nil {
		return RepoData{}, err
	}

	// Build sorted TopDirs (max 5).
	type dirKV struct {
		name  string
		files int
	}
	var dirs []dirKV
	for name, cnt := range dirCounts {
		dirs = append(dirs, dirKV{name: name, files: cnt})
	}
	sort.Slice(dirs, func(i, j int) bool {
		if dirs[i].files != dirs[j].files {
			return dirs[i].files > dirs[j].files
		}
		return dirs[i].name < dirs[j].name
	})
	if len(dirs) > 5 {
		dirs = dirs[:5]
	}

	topDirs := make([]DirEntry, 0, len(dirs))
	for _, d := range dirs {
		topLang := pickDominantLang(dirLangCounts[d.name])
		topDirs = append(topDirs, DirEntry{
			Name:  d.name,
			Files: d.files,
			Lang:  topLang,
		})
	}

	if len(topDirs) == 0 {
		topDirs = []DirEntry{{Name: "src", Files: 1, Lang: "Go"}}
	}

	return RepoData{
		Title:      title,
		Files:      validFiles,
		TODO:       todoCount,
		FIXME:      fixmeCount,
		BranchSnow: estimateBranchSnow(now, ages),
		Langs:      langCounts,
		TopDirs:    topDirs,
	}, nil
}

func pickDominantLang(m map[string]int) string {
	bestKey := "Other"
	bestVal := -1
	for k, v := range m {
		if v > bestVal || (v == bestVal && k < bestKey) {
			bestKey = k
			bestVal = v
		}
	}
	return bestKey
}

func countMarkersInFile(path string) (todo, fixme int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()

	head := make([]byte, 512)
	n, err := f.Read(head)
	if err != nil && err != io.EOF {
		return 0, 0
	}
	if bytes.IndexByte(head[:n], 0) >= 0 {
		return 0, 0
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, 0
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		todo += len(reTODO.FindAllIndex(line, -1))
		fixme += len(reFIXME.FindAllIndex(line, -1))
	}
	return todo, fixme
}
