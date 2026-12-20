package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

const (
	starCY   = 142.0
	treeTopY = 152.0
	treeBotY = 468.0
)

type LangDef struct {
	Key   string
	Short string
	Color string
	Exts  []string
}

var langDefs = []LangDef{
	{Key: "Go", Short: "Go", Color: "#00ADD8", Exts: []string{"go", "mod", "sum"}},
	{Key: "TypeScript", Short: "TS", Color: "#3178C6", Exts: []string{"ts", "tsx", "mts", "cts"}},
	{Key: "JavaScript", Short: "JS", Color: "#F7DF1E", Exts: []string{"js", "jsx", "mjs", "cjs"}},
	{Key: "Python", Short: "Py", Color: "#3776AB", Exts: []string{"py", "pyi"}},
	{Key: "Rust", Short: "Rust", Color: "#DEA584", Exts: []string{"rs"}},
	{Key: "C/C++", Short: "C++", Color: "#659AD2", Exts: []string{"c", "h", "cc", "cpp", "hpp"}},
	{Key: "HTML/CSS", Short: "Web", Color: "#E34F26", Exts: []string{"html", "htm", "css", "scss", "less"}},
	{Key: "SQL", Short: "SQL", Color: "#38BDF8", Exts: []string{"sql"}},
	{Key: "Shell", Short: "Sh", Color: "#22C55E", Exts: []string{"sh", "bash", "zsh", "ps1"}},
	{Key: "Markdown", Short: "MD", Color: "#E2E8F0", Exts: []string{"md", "mdx"}},
	{Key: "YAML", Short: "YAML", Color: "#A78BFA", Exts: []string{"yaml", "yml", "json", "toml", "ini"}},
}

var snowOverrides = map[string]int{
	"clear":    0,
	"light":    12,
	"heavy":    40,
	"blizzard": 60,
}

type NormalizedLang struct {
	Key   string
	Short string
	Color string
	Pct   float64
}

type DirEntry struct {
	Name  string
	Files int
	Lang  string
}

type RepoData struct {
	Title      string
	Files      int
	Commits    int
	Stars      int
	TODO       int
	FIXME      int
	BranchSnow int
	Langs      map[string]int
	TopDirs    []DirEntry
}

type RenderOptions struct {
	Title           string
	Theme           string
	Stars           int
	MinSkyStars     int
	MaxSkyStars     int
	StarCalloutText string
	ShowStarCallout bool
	SnowMode        string
	BranchSnow      int
	Wind            float64
	GarlandStyle    string
	WaveSpeed       float64
	FlightMode      string
	ReindeerCount   int
	FlightSpeed     float64
	ShowPenguins    bool
	ShowFootprints  bool
	PrintLife       string
	AnimalSpeed     float64
	ShowFooter      bool
	NoAnim          bool
}

type RenderMeta struct {
	SkyStarCount  int
	FlakeCount    int
	TierCount     int
	OrnamentCount int
}

func defaultRenderOptions() RenderOptions {
	return RenderOptions{
		Theme:           "auto",
		Stars:           0,
		MinSkyStars:     20,
		MaxSkyStars:     120,
		StarCalloutText: "★ Star me?",
		ShowStarCallout: true,
		SnowMode:        "auto",
		BranchSnow:      -1,
		Wind:            0.30,
		GarlandStyle:    "warm",
		WaveSpeed:       1.0,
		FlightMode:      "cruise",
		ReindeerCount:   3,
		FlightSpeed:     1.0,
		ShowPenguins:    true,
		ShowFootprints:  true,
		PrintLife:       "normal",
		AnimalSpeed:     1.0,
		ShowFooter:      true,
		NoAnim:          false,
	}
}

// fnv1a32 strictly matches reference.html's JS fnv1a32 (UTF-16 code units).
func fnv1a32(s string) uint32 {
	if s == "" {
		s = "repo-tree"
	}
	var h uint32 = 2166136261
	for _, u := range utf16.Encode([]rune(s)) {
		h ^= uint32(u)
		h *= 16777619
	}
	return h
}

// mulberry32 strictly matches reference.html's JS mulberry32 PRNG.
func mulberry32(seed uint32) func() float64 {
	a := seed
	return func() float64 {
		a += 0x6D2B79F5
		t := (a ^ (a >> 15)) * (1 | a)
		t = (t + (t^(t>>7))*(61|t)) ^ t
		return float64(t^(t>>14)) / 4294967296.0
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func shadeHex(hex string, amt float64) string {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return hex
	}
	num, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return hex
	}
	clampByte := func(v float64) int {
		r := int(math.Round(v))
		if r < 0 {
			return 0
		}
		if r > 255 {
			return 255
		}
		return r
	}
	r := clampByte(float64((num>>16)&255) * (1 + amt))
	g := clampByte(float64((num>>8)&255) * (1 + amt))
	b := clampByte(float64(num&255) * (1 + amt))
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func getLangDef(key string) LangDef {
	for _, l := range langDefs {
		if l.Key == key {
			return l
		}
	}
	short := "Other"
	if key != "" {
		runes := []rune(key)
		if len(runes) > 4 {
			short = string(runes[:4])
		} else {
			short = key
		}
	} else {
		key = "Other"
	}
	return LangDef{
		Key:   key,
		Short: short,
		Color: "#94a3b8",
	}
}

func getNormalizedLangs(langs map[string]int) []NormalizedLang {
	type kv struct {
		key string
		val int
	}
	var entries []kv
	total := 0
	for k, v := range langs {
		if v > 0 {
			entries = append(entries, kv{key: k, val: v})
			total += v
		}
	}
	if len(entries) == 0 {
		return []NormalizedLang{{Key: "Go", Short: "Go", Color: "#00ADD8", Pct: 100}}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].val != entries[j].val {
			return entries[i].val > entries[j].val
		}
		return entries[i].key < entries[j].key
	})
	if total <= 0 {
		total = 1
	}
	out := make([]NormalizedLang, 0, len(entries))
	for _, e := range entries {
		def := getLangDef(e.key)
		out = append(out, NormalizedLang{
			Key:   def.Key,
			Short: def.Short,
			Color: def.Color,
			Pct:   (float64(e.val) / float64(total)) * 100.0,
		})
	}
	return out
}

func displayUnits(s string) float64 {
	u := 0.0
	for _, r := range s {
		if r > 255 {
			u += 1.75
		} else {
			u += 1.0
		}
	}
	return u
}

func truncateUnits(s string, maxUnits float64) string {
	if displayUnits(s) <= maxUnits {
		return s
	}
	var b strings.Builder
	u := 0.0
	for _, r := range s {
		cw := 1.0
		if r > 255 {
			cw = 1.75
		}
		if u+cw+1.0 > maxUnits {
			b.WriteRune('…')
			return b.String()
		}
		b.WriteRune(r)
		u += cw
	}
	return b.String()
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(runes[:max-1]) + "…"
}

func fmtComma(n int) string {
	if n < 0 {
		return "-" + fmtComma(-n)
	}
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func calcTiers(files int) int {
	n := files
	if n < 4 {
		n = 4
	}
	return clampInt(int(math.Round(3.6+math.Log2(float64(n))*0.31)), 5, 7)
}

func calcSkyStarCount(stars, minS, maxS int) int {
	if minS <= 0 {
		minS = 5
	}
	if maxS <= 0 {
		maxS = 40
	}
	lo, hi := minS, maxS
	if lo > hi {
		lo, hi = hi, lo
	}
	if stars < 0 {
		stars = 0
	}
	ratio := math.Min(1.0, math.Log1p(float64(stars))/math.Log1p(20000.0))
	return clampInt(int(math.Round(float64(lo)+float64(hi-lo)*math.Pow(ratio, 1.1))), lo, hi)
}

func calcSnowflakeCount(commits int, snowMode string) int {
	if snowMode != "" && snowMode != "auto" {
		if v, ok := snowOverrides[snowMode]; ok {
			return v
		}
	}
	if commits <= 0 {
		return 4
	}
	ratio := math.Min(1.0, math.Log1p(float64(commits))/math.Log1p(10000.0))
	return clampInt(int(math.Round(4.0+56.0*math.Pow(ratio, 1.75))), 4, 60)
}

func treeHalfWidthAtY(y float64) float64 {
	t := clampFloat((y-treeTopY)/(treeBotY-treeTopY), 0, 1)
	return 14.0 + math.Pow(t, 0.92)*144.0
}

func fmtFix(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	if prec > 0 && strings.HasPrefix(s, "-0.") {
		allZero := true
		for i := 3; i < len(s); i++ {
			if s[i] != '0' {
				allZero = false
				break
			}
		}
		if allZero {
			return s[1:]
		}
	}
	return s
}
