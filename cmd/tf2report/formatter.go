package main

import (
	"fmt"
	"io"

	"github.com/germainlefebvre4/tf2report/pkg/config"
	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/report"
)

// svgFlags groups the command-line flags that only apply to the svg format.
type svgFlags struct {
	iconsDir   string
	showValues bool // flag only: never read from the configuration or the environment
	view       diagram.View
	style      report.Style
	iso        report.IsoOptions
	given      givenFlags
}

// givenFlags records which isometric flags were given on the command line, to
// tell the user (in verbose mode) when they have no effect.
type givenFlags struct {
	style   bool
	options []string // names without the leading dashes, in the order of the help
}

// newFormatter builds the formatter for the resolved format. The svg format needs
// to know which filters were given and the svg-only flags; every other format goes
// through report.NewFormatter. With a format other than svg, the svg-only flags are
// ignored and, in verbose mode, a notice says so.
func newFormatter(format report.Format, cfg *config.Config, flags svgFlags, verbose bool, stderr io.Writer) (report.Formatter, error) {
	if format != report.FormatSVG {
		if verbose {
			// A failed write to standard error has no recovery.
			if flags.iconsDir != "" {
				_, _ = fmt.Fprintln(stderr, "--icons-dir is ignored: it only applies to the svg format")
			}
			if flags.showValues {
				_, _ = fmt.Fprintln(stderr, "--show-values is ignored: it only applies to the svg format")
			}
			// The style may have selected the architecture view itself: only a view
			// the user asked for is reported.
			if cfg.DiagramView == "architecture" {
				_, _ = fmt.Fprintln(stderr, "--view is ignored: it only applies to the svg format")
			}
			if flags.given.style {
				_, _ = fmt.Fprintln(stderr, "--style is ignored: it only applies to the svg format")
			}
			for _, name := range flags.given.options {
				_, _ = fmt.Fprintf(stderr, "--%s is ignored: it only applies to the svg format\n", name)
			}
		}
		return report.NewFormatter(format)
	}
	opts := report.SVGOptions{
		IconsDir:       flags.iconsDir,
		ShowValues:     flags.showValues,
		View:           flags.view,
		TypeFiltered:   len(cfg.Filters.ResourceTypes) > 0,
		ActionFiltered: len(cfg.Filters.Actions) > 0,
		Style:          flags.style,
		Iso:            flags.iso,
		// A warning is a fact the user can act on: it is never limited to verbose mode.
		OnWarn: func(msg string) { _, _ = fmt.Fprintln(stderr, msg) },
	}
	if verbose && flags.style == report.StyleFlat {
		for _, name := range flags.given.options {
			_, _ = fmt.Fprintf(stderr, "--%s is ignored: it only applies to the isometric style\n", name)
		}
	}
	if verbose {
		opts.OnSkip = func(file, reason string) {
			_, _ = fmt.Fprintf(stderr, "skipped icon %s: %s\n", file, reason)
		}
	}
	return report.NewSVGFormatter(opts), nil
}
