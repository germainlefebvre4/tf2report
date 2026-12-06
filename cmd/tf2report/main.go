package main

import (
	"fmt"
	"os"

	"github.com/germainlefebvre4/tf2report/pkg/config"
	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/report"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
	"github.com/spf13/cobra"
)

var (
	cfgFile       string
	planPath      string
	outputFormat  string
	resourceTypes []string
	actions       []string
	verbose       bool
	iconsDir      string
	diagramView   string
	showValues    bool
	diagramStyle  string
	gridFlag      bool
	labelsFlag    bool
	arrowWidth    int
	imageWidth    int
	imageHeight   int
	background    string
	appVersion    = "dev"
	buildTime     = "unknown"
	buildCommit   = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "tf2report",
	Short: "Summarize Terraform plan changes into human-readable reports",
	Long: `tf2report analyzes Terraform plan files and generates resource change reports.

It parses Terraform plan JSON files, extracts resource changes, and generates
summaries in multiple output formats including Markdown, plain text, JSON, and SVG.`,
	RunE:    run,
	Version: appVersion,
}

func init() {
	// Custom version template to include build time
	versionTemplate := fmt.Sprintf("tf2report\nVersion: %s\nCommit: %s\nBuild time: %s\n", appVersion, buildCommit, buildTime)
	rootCmd.SetVersionTemplate(versionTemplate)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path (default: ./tf2report.yaml)")
	rootCmd.Flags().StringVarP(&planPath, "plan", "p", "", "path to Terraform plan JSON file")
	rootCmd.Flags().StringVarP(&outputFormat, "format", "f", "", "output format (markdown, text, json, svg)")
	rootCmd.Flags().StringSliceVarP(&resourceTypes, "type", "t", []string{}, "filter by resource type (can be specified multiple times)")
	rootCmd.Flags().StringSliceVarP(&actions, "action", "a", []string{}, "filter by action (create, update, delete, replace, no-op)")
	rootCmd.Flags().StringVar(&iconsDir, "icons-dir", "", "directory of SVG icons for the svg format (read-only, not recursive)")
	rootCmd.Flags().StringVar(&diagramView, "view", "",
		"view of the svg diagram: modules (group by provider and module) or architecture (group by network and function)")
	rootCmd.Flags().BoolVar(&showValues, "show-values", false,
		"show previous and new values of non-sensitive attributes in svg tooltips (hidden by default)")
	rootCmd.Flags().StringVar(&diagramStyle, "style", "",
		"style of the svg diagram: flat or isometric (isometric uses the architecture view)")
	rootCmd.Flags().BoolVar(&gridFlag, "grid", true, "show the floor grid of the isometric style")
	rootCmd.Flags().BoolVar(&labelsFlag, "labels", true, "show the resource labels of the isometric style (names stay in tooltips)")
	rootCmd.Flags().IntVar(&arrowWidth, "arrow-width", 2, "arrow thickness in pixels of the isometric style (1 to 6)")
	rootCmd.Flags().IntVar(&imageWidth, "width", 0, "width in pixels of the isometric image (0, or 320 to 20000; 0 is computed)")
	rootCmd.Flags().IntVar(&imageHeight, "height", 0, "height in pixels of the isometric image (0, or 320 to 20000; 0 is computed)")
	rootCmd.Flags().StringVar(&background, "background", "",
		"background of the isometric image: transparent, light or dark (default light)")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
}

func run(cmd *cobra.Command, args []string) error {
	// Load configuration
	loader := config.NewLoader()
	cfg, err := loader.Load(cfgFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	applyFlagOverrides(cmd, cfg)

	// An unknown view stops the tool before the plan is read, whatever the format.
	view, err := report.ParseView(cfg.DiagramView)
	if err != nil {
		return err
	}

	// The style, its compatibility with the view and the render options are checked
	// before the plan is read, whatever the format: an invalid value is a mistake.
	style, view, iso, err := resolveStyle(cfg, view)
	if err != nil {
		return err
	}

	// Validate plan file path
	if cfg.TerraformPlanPath == "" {
		return fmt.Errorf("terraform plan path not specified (use --plan or config file)")
	}

	// Check if file exists
	if _, err := os.Stat(cfg.TerraformPlanPath); os.IsNotExist(err) {
		return fmt.Errorf("plan file not found: %s", cfg.TerraformPlanPath)
	}

	// Parse plan file
	parser := terraform.NewParser()
	plan, err := parser.ParseFile(cfg.TerraformPlanPath)
	if err != nil {
		return fmt.Errorf("failed to parse plan: %w", err)
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Parsed plan with %d resource changes\n", len(plan.ResourceChanges))
	}

	// Apply filters
	changes := plan.ResourceChanges
	if len(cfg.Filters.ResourceTypes) > 0 {
		changes = terraform.FilterByType(changes, cfg.Filters.ResourceTypes)
		if verbose {
			fmt.Fprintf(os.Stderr, "Filtered by type: %d resources remain\n", len(changes))
		}
	}
	if len(cfg.Filters.Actions) > 0 {
		actionTypes := cfg.Filters.GetActionTypes()
		changes = terraform.FilterByAction(changes, actionTypes)
		if verbose {
			fmt.Fprintf(os.Stderr, "Filtered by action: %d resources remain\n", len(changes))
		}
	}

	// Update plan with filtered changes
	plan.ResourceChanges = changes

	// Generate summary
	summary := terraform.NewSummary(plan.ResourceChanges)

	// Parse output format
	format, err := report.ParseFormat(cfg.OutputFormat)
	if err != nil {
		return err
	}

	// Create formatter
	formatter, err := newFormatter(format, cfg, svgFlags{
		iconsDir: iconsDir, showValues: showValues, view: view, style: style, iso: iso, given: givenIsoFlags(cmd),
	}, verbose, os.Stderr)
	if err != nil {
		return err
	}

	// Generate report
	if err := formatter.Format(plan, summary, os.Stdout); err != nil {
		return fmt.Errorf("failed to generate report: %w", err)
	}

	return nil
}

// applyFlagOverrides lets the command-line flags override the configuration.
func applyFlagOverrides(cmd *cobra.Command, cfg *config.Config) {
	if planPath != "" {
		cfg.TerraformPlanPath = planPath
	}
	if outputFormat != "" {
		cfg.OutputFormat = outputFormat
	}
	if len(resourceTypes) > 0 {
		cfg.Filters.ResourceTypes = resourceTypes
	}
	if len(actions) > 0 {
		cfg.Filters.Actions = actions
	}
	if diagramView != "" {
		cfg.DiagramView = diagramView
	}
	if cmd.Flags().Changed("view") {
		cfg.DiagramViewSet = true
	}
	applyIsoFlags(cmd, cfg)
	if verbose {
		cfg.Verbosity = "debug"
	}
}

// resolveStyle validates the style and the render options and returns the view to
// draw: the isometric style always uses the architecture view, and stops when the
// modules view was asked for explicitly.
func resolveStyle(cfg *config.Config, view diagram.View) (report.Style, diagram.View, report.IsoOptions, error) {
	style, err := report.ParseStyle(cfg.DiagramStyle)
	if err != nil {
		return style, view, report.IsoOptions{}, err
	}
	if style == report.StyleIsometric {
		if cfg.DiagramViewSet && view == diagram.ViewModules {
			return style, view, report.IsoOptions{}, fmt.Errorf("--style isometric is available on the architecture view only (got view modules)")
		}
		view = diagram.ViewArchitecture
	}
	iso, err := report.NewIsoOptions(cfg.DiagramGrid, cfg.DiagramLabels, cfg.DiagramArrowWidth,
		cfg.DiagramWidth, cfg.DiagramHeight, cfg.DiagramBackground)
	return style, view, iso, err
}

// isoFlagNames lists the render options of the isometric style, in the order of
// the help.
var isoFlagNames = []string{"grid", "labels", "arrow-width", "width", "height", "background"}

// applyIsoFlags lets a flag override the configuration only when it was given, so
// that an absent --grid does not undo diagram_grid: false.
func applyIsoFlags(cmd *cobra.Command, cfg *config.Config) {
	flags := cmd.Flags()
	if flags.Changed("style") {
		cfg.DiagramStyle = diagramStyle
	}
	if flags.Changed("grid") {
		cfg.DiagramGrid = gridFlag
	}
	if flags.Changed("labels") {
		cfg.DiagramLabels = labelsFlag
	}
	if flags.Changed("arrow-width") {
		cfg.DiagramArrowWidth = arrowWidth
	}
	if flags.Changed("width") {
		cfg.DiagramWidth = imageWidth
	}
	if flags.Changed("height") {
		cfg.DiagramHeight = imageHeight
	}
	if flags.Changed("background") {
		cfg.DiagramBackground = background
	}
}

// givenIsoFlags returns the render options that were given on the command line.
func givenIsoFlags(cmd *cobra.Command) givenFlags {
	g := givenFlags{style: cmd.Flags().Changed("style")}
	for _, name := range isoFlagNames {
		if cmd.Flags().Changed(name) {
			g.options = append(g.options, name)
		}
	}
	return g
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
