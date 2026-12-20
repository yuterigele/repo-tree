package main

import (
	"encoding/xml"
	"strings"
	"testing"
)

func sampleRepoData() RepoData {
	return RepoData{
		Title:      "demo-repo",
		Files:      184,
		Commits:    420,
		TODO:       4,
		FIXME:      2,
		BranchSnow: 36,
		Langs: map[string]int{
			"Go":       52,
			"YAML":     26,
			"Markdown": 22,
		},
		TopDirs: []DirEntry{
			{Name: "cmd", Files: 28, Lang: "Go"},
			{Name: "internal", Files: 84, Lang: "Go"},
			{Name: "deploy", Files: 40, Lang: "YAML"},
			{Name: "docs", Files: 32, Lang: "Markdown"},
		},
	}
}

func assertValidXML(t *testing.T, svg string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				return
			}
			t.Fatalf("invalid XML: %v", err)
		}
	}
}

func TestGenerateSVGValidXMLAndCoreLayers(t *testing.T) {
	data := sampleRepoData()
	opts := defaultRenderOptions()
	opts.Stars = 128

	svg, meta := generateSVG(data, opts)
	assertValidXML(t, svg)

	checks := []string{
		`viewBox="0 0 800 580"`,
		`translate(400,142)`,
		`prefers-reduced-motion: reduce`,
		`prefers-color-scheme: light`,
		`x="24" y="539" width="752" height="32" rx="16"`,
		`x1="212" y1="547" x2="212" y2="563"`,
		`x1="432" y1="547" x2="432" y2="563"`,
		`x1="654" y1="547" x2="654" y2="563"`,
		`rudolph-glow`,
		`pg-slide-a`,
		`pg-slide-b`,
		`stroke="#92400e"`,
		`stroke="#78350f"`,
	}
	for _, c := range checks {
		if !strings.Contains(svg, c) {
			t.Errorf("expected SVG to contain %q", c)
		}
	}

	forbidden := []string{"<script", "http://", "https://"}
	for _, f := range forbidden {
		// Allow xmlns="http://www.w3.org/2000/svg"
		cleaned := strings.ReplaceAll(svg, `xmlns="http://www.w3.org/2000/svg"`, "")
		if strings.Contains(strings.ToLower(cleaned), f) {
			t.Errorf("SVG must not contain %q", f)
		}
	}

	if meta.SkyStarCount < opts.MinSkyStars || meta.SkyStarCount > opts.MaxSkyStars {
		t.Errorf("skyStarCount %d outside [%d, %d]", meta.SkyStarCount, opts.MinSkyStars, opts.MaxSkyStars)
	}
	if meta.TierCount < 5 || meta.TierCount > 7 {
		t.Errorf("tierCount %d outside [5, 7]", meta.TierCount)
	}
}

func TestGenerateSVGEscapesXSSAndSpecialChars(t *testing.T) {
	data := sampleRepoData()
	data.Title = `<script>alert("x&y")</script>`
	data.TopDirs = []DirEntry{
		{Name: `a<b>&"`, Files: 10, Lang: "Go"},
	}

	opts := defaultRenderOptions()
	opts.Title = data.Title
	opts.StarCalloutText = `<img src=x>`

	svg, _ := generateSVG(data, opts)
	assertValidXML(t, svg)

	if strings.Contains(svg, "<script>") {
		t.Fatal("unescaped <script> found in SVG")
	}
	if strings.Contains(svg, "<img ") {
		t.Fatal("unescaped <img> found in SVG")
	}
}

func TestGenerateSVGDeterministic(t *testing.T) {
	data := sampleRepoData()
	opts := defaultRenderOptions()
	opts.Stars = 280

	a, _ := generateSVG(data, opts)
	b, _ := generateSVG(data, opts)
	if a != b {
		t.Fatal("expected byte-for-byte identical SVG across repeated calls")
	}
}

func TestGenerateSVGNoAnim(t *testing.T) {
	data := sampleRepoData()
	opts := defaultRenderOptions()
	opts.NoAnim = true

	svg, _ := generateSVG(data, opts)
	assertValidXML(t, svg)

	if strings.Contains(svg, "@keyframes") {
		t.Fatal("expected no @keyframes when -no-anim is set")
	}
	if strings.Contains(svg, "animation:") || strings.Contains(svg, "animation-duration:") || strings.Contains(svg, "animation-delay:") {
		t.Fatal("expected no animation declarations when -no-anim is set")
	}
}

func TestGenerateSVGSleighHiddenPlacesGifts(t *testing.T) {
	data := sampleRepoData()
	opts := defaultRenderOptions()
	opts.FlightMode = "hidden"

	svg, _ := generateSVG(data, opts)
	assertValidXML(t, svg)

	if strings.Contains(svg, `class="rudolph-glow"`) || strings.Contains(svg, `fill="url(#sleighBody)"`) {
		t.Fatal("expected sleigh to be hidden when FlightMode=hidden")
	}
	if !strings.Contains(svg, `cy="493.5"`) {
		t.Fatal("expected ground gift shadows under the tree when FlightMode=hidden")
	}
}

func TestDisplayAndTruncateUnits(t *testing.T) {
	if got := displayUnits("abc"); got != 3.0 {
		t.Fatalf("expected 3.0, got %v", got)
	}
	if got := displayUnits("中文a"); got != 4.5 {
		t.Fatalf("expected 4.5, got %v", got)
	}
	trunc := truncateUnits("非常非常长的中文仓库名称repo", 10)
	if !strings.HasSuffix(trunc, "…") {
		t.Fatalf("expected ellipsis suffix, got %q", trunc)
	}
	if displayUnits(trunc) > 10.5 {
		t.Fatalf("truncated string too wide: %q (%v)", trunc, displayUnits(trunc))
	}
}
