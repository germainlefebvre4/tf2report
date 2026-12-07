package report

import (
	"fmt"
	"io"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// SVGOptions configures the SVG formatter.
type SVGOptions struct {
	// IconsDir is an optional directory of icons; empty means built-in glyphs only.
	IconsDir string
	// TypeFiltered and ActionFiltered tell whether the user gave a type or an
	// action filter; they decide no-op visibility and dependency context.
	TypeFiltered   bool
	ActionFiltered bool
	// ShowValues adds the previous and new values of non-sensitive attributes to
	// the tooltips. Values marked sensitive or under a secret-looking name are
	// never shown. Default off.
	ShowValues bool
	// View selects how resources are grouped: by provider and module (the
	// default) or by network and function. See ParseView.
	View diagram.View
	// OnSkip, when set, is called for each icon file that is skipped. The
	// formatter itself never writes to standard error.
	OnSkip func(file, reason string)
	// Style selects the rendering: flat (the default) or isometric. The isometric
	// style always draws the architecture view.
	Style Style
	// Iso holds the render options of the isometric style; the flat style ignores
	// them. Build it with NewIsoOptions. The zero value stands for the defaults
	// (a valid IsoOptions never has an arrow width of 0).
	Iso IsoOptions
	// OnWarn, when set, is called once per readability warning of the isometric
	// style, in a fixed order. The formatter itself never writes to standard error.
	OnWarn func(string)
}

// SVGFormatter draws the resources of a plan as an SVG architecture diagram.
type SVGFormatter struct {
	opts SVGOptions
}

// NewSVGFormatter creates an SVG formatter with the given options.
func NewSVGFormatter(opts SVGOptions) *SVGFormatter {
	return &SVGFormatter{opts: opts}
}

// Format builds, lays out and renders the Scene, then writes the document once.
// The summary is not used. An invalid icons directory fails before any output.
func (f *SVGFormatter) Format(plan *terraform.Plan, _ *terraform.Summary, w io.Writer) error {
	icons, err := newIconSet(f.opts.IconsDir, f.opts.OnSkip)
	if err != nil {
		return err
	}
	view := f.opts.View
	if f.opts.Style == StyleIsometric {
		view = diagram.ViewArchitecture
	}
	scene, err := diagram.Build(plan, diagram.Options{
		TypeFiltered:   f.opts.TypeFiltered,
		ActionFiltered: f.opts.ActionFiltered,
		ShowValues:     f.opts.ShowValues,
		View:           view,
	})
	if err != nil {
		return fmt.Errorf("failed to build diagram: %w", err)
	}

	var doc string
	if f.opts.Style == StyleIsometric {
		diagram.LayoutIso(scene)
		doc = renderIso(scene, icons, f.opts.Iso.orDefault(), f.opts.OnWarn)
	} else {
		diagram.Layout(scene)
		doc = renderScene(scene, icons)
	}
	if _, err := io.WriteString(w, doc); err != nil {
		return fmt.Errorf("failed to write svg: %w", err)
	}
	return nil
}
