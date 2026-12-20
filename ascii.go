package main

import (
	"fmt"
	"os"
	"strings"
)

func shouldUseColor(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func renderASCII(data RepoData, opts RenderOptions, meta RenderMeta, useColor bool) string {
	color := func(code, text string) string {
		if !useColor {
			return text
		}
		return "\x1b[" + code + "m" + text + "\x1b[0m"
	}

	title := opts.Title
	if title == "" {
		title = data.Title
	}
	if title == "" {
		title = "repo-tree"
	}

	rows := meta.TierCount + 3
	width := rows*2 + 11
	lines := make([]string, 0, rows+8)

	if opts.FlightMode != "hidden" {
		deer := strings.Repeat(" >O", clampInt(opts.ReindeerCount, 1, 3))
		sleigh := fmt.Sprintf("    ~~~ [gifts] (Santa)===%s*       (O)", deer)
		lines = append(lines, color("33", sleigh))
	}

	padStar := strings.Repeat(" ", width/2)
	callout := ""
	if opts.ShowStarCallout && strings.TrimSpace(opts.StarCalloutText) != "" {
		callout = "  (" + strings.TrimSpace(opts.StarCalloutText) + ")"
	}
	lines = append(lines, padStar+color("1;33", "★")+color("33", callout))

	for r := 1; r <= rows; r++ {
		n := r*2 - 1
		var inner strings.Builder
		for k := 0; k < n; k++ {
			switch {
			case k%5 == 2 && opts.GarlandStyle != "off":
				inner.WriteString(color("1;33", "•"))
			case k%7 == 3 && data.TODO > 0:
				inner.WriteString(color("33", "◆"))
			case k%9 == 4 && data.FIXME > 0:
				inner.WriteString(color("1;31", "!"))
			default:
				inner.WriteString(color("32", "^"))
			}
		}
		pad := (width - n) / 2
		if pad < 0 {
			pad = 0
		}
		lines = append(lines, strings.Repeat(" ", pad)+inner.String())
	}

	trunkPad := width/2 - 1
	if trunkPad < 0 {
		trunkPad = 0
	}
	lines = append(lines, strings.Repeat(" ", trunkPad)+color("33", "|||"))

	if opts.ShowPenguins {
		side := width/2 - 12
		if side < 2 {
			side = 2
		}
		ice := strings.Repeat("~", side) + " ===_(o>   ~~~   ===_(o> " + strings.Repeat("~", side)
		lines = append(lines, color("36", ice))
	}

	lines = append(lines, color("90", strings.Repeat("─", width)))
	summary := fmt.Sprintf("%s · ★ %s · %s commits · sky %d · snow %d",
		title, fmtComma(opts.Stars), fmtComma(data.Commits), meta.SkyStarCount, meta.FlakeCount)
	lines = append(lines, summary)

	return strings.Join(lines, "\n") + "\n"
}
