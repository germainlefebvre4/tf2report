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
			if flags.view == diagram.ViewArchitecture {
				_, _ = fmt.Fprintln(stderr, "--view is ignored: it only applies to the svg format")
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
	}
	if verbose {
		opts.OnSkip = func(file, reason string) {
			_, _ = fmt.Fprintf(stderr, "skipped icon %s: %s\n", file, reason)
		}
	}
	return report.NewSVGFormatter(opts), nil
}
