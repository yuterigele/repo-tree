package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	opts := defaultRenderOptions()
	var (
		outPath    string
		format     string
		noCallout  bool
		noPenguins bool
		noFooter   bool
	)

	flag.StringVar(&outPath, "out", "repo-tree.svg", "Output SVG path (use '-' for stdout)")
	flag.StringVar(&format, "format", "svg", "Output format: svg, ascii, or both")
	flag.StringVar(&opts.Theme, "theme", opts.Theme, "SVG theme: auto, dark, or light")
	flag.StringVar(&opts.Title, "title", "", "Override repository title")
	flag.IntVar(&opts.Stars, "stars", 0, "Star count for sky density (offline, no API calls)")
	flag.IntVar(&opts.MinSkyStars, "min-sky", opts.MinSkyStars, "Minimum sky stars")
	flag.IntVar(&opts.MaxSkyStars, "max-sky", opts.MaxSkyStars, "Maximum sky stars")
	flag.StringVar(&opts.StarCalloutText, "star-text", opts.StarCalloutText, "Callout bubble text near top star")
	flag.BoolVar(&noCallout, "no-callout", false, "Hide the top star callout bubble")
	flag.StringVar(&opts.SnowMode, "snow", opts.SnowMode, "Snow mode: auto, clear, light, heavy, or blizzard")
	flag.IntVar(&opts.BranchSnow, "branch-snow", -1, "Override branch snow coverage (0-100, -1 for auto)")
	flag.Float64Var(&opts.Wind, "wind", opts.Wind, "Snow wind slant (-1.0 to 1.0)")
	flag.StringVar(&opts.GarlandStyle, "garland", opts.GarlandStyle, "Garland style: warm, vintage, champagne, or off")
	flag.StringVar(&opts.FlightMode, "sleigh", opts.FlightMode, "Sleigh mode: cruise, hover, static, or hidden")
	flag.IntVar(&opts.ReindeerCount, "reindeer", opts.ReindeerCount, "Number of reindeer (1-3)")
	flag.BoolVar(&noPenguins, "no-penguins", false, "Hide sliding emperor penguins on the ice")
	flag.BoolVar(&noFooter, "no-footer", false, "Hide the 4-zone frosted footer pill")
	flag.BoolVar(&opts.NoAnim, "no-anim", false, "Disable all CSS animations (static SVG)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: repo-tree [flags] [path]\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	opts.ShowStarCallout = !noCallout
	opts.ShowPenguins = !noPenguins
	opts.ShowFooter = !noFooter

	format = strings.ToLower(strings.TrimSpace(format))
	opts.Theme = strings.ToLower(strings.TrimSpace(opts.Theme))
	opts.SnowMode = strings.ToLower(strings.TrimSpace(opts.SnowMode))
	opts.GarlandStyle = strings.ToLower(strings.TrimSpace(opts.GarlandStyle))
	opts.FlightMode = strings.ToLower(strings.TrimSpace(opts.FlightMode))

	switch format {
	case "svg", "ascii", "both":
	default:
		fmt.Fprintf(os.Stderr, "repo-tree: invalid -format %q (want svg, ascii, or both)\n", format)
		os.Exit(2)
	}

	switch opts.Theme {
	case "auto", "dark", "light":
	default:
		fmt.Fprintf(os.Stderr, "repo-tree: invalid -theme %q (want auto, dark, or light)\n", opts.Theme)
		os.Exit(2)
	}

	switch opts.SnowMode {
	case "auto", "clear", "light", "heavy", "blizzard":
	default:
		fmt.Fprintf(os.Stderr, "repo-tree: invalid -snow %q (want auto, clear, light, heavy, or blizzard)\n", opts.SnowMode)
		os.Exit(2)
	}

	switch opts.GarlandStyle {
	case "warm", "vintage", "champagne", "off":
	default:
		fmt.Fprintf(os.Stderr, "repo-tree: invalid -garland %q (want warm, vintage, champagne, or off)\n", opts.GarlandStyle)
		os.Exit(2)
	}

	switch opts.FlightMode {
	case "cruise", "hover", "static", "hidden":
	default:
		fmt.Fprintf(os.Stderr, "repo-tree: invalid -sleigh %q (want cruise, hover, static, or hidden)\n", opts.FlightMode)
		os.Exit(2)
	}

	opts.ReindeerCount = clampInt(opts.ReindeerCount, 1, 3)

	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}

	data, err := scanRepo(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "repo-tree: scan failed: %v\n", err)
		os.Exit(1)
	}
	data.Commits = getCommitCount(root)

	svg, meta := generateSVG(data, opts)

	if format == "svg" || format == "both" {
		if outPath == "-" {
			if _, err := os.Stdout.WriteString(svg); err != nil {
				fmt.Fprintf(os.Stderr, "repo-tree: write stdout failed: %v\n", err)
				os.Exit(1)
			}
			if !strings.HasSuffix(svg, "\n") {
				_, _ = os.Stdout.WriteString("\n")
			}
		} else {
			if err := os.WriteFile(outPath, []byte(svg+"\n"), 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "repo-tree: write %s failed: %v\n", outPath, err)
				os.Exit(1)
			}
		}
	}

	if format == "ascii" || format == "both" {
		out := os.Stdout
		if format == "both" && outPath == "-" {
			out = os.Stderr
		}
		_, _ = out.WriteString(renderASCII(data, opts, meta, shouldUseColor(out)))
	}
}
