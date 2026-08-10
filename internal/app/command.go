// Package app wires the photogrouper command together.
package app

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/eaardal/photogrouper/internal/grouping"
	"github.com/eaardal/photogrouper/internal/mover"
	"github.com/eaardal/photogrouper/internal/photodate"
	"github.com/eaardal/photogrouper/internal/scan"
	"github.com/urfave/cli/v3"
)

const (
	commandName = "photogrouper"
	flagDryRun  = "dry-run"
	flagSource  = "source"
	flagDest    = "dest"
)

// errMissingSource reports an invocation with no directory to read from. The
// flag is not marked Required so that this message, and the one about stray
// positional arguments, get to explain the problem instead.
var errMissingSource = errors.New("no directory to sort: pass --source DIR (and optionally --dest DIR)")

// NewCommand builds the photogrouper CLI.
func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  commandName,
		Usage: "Sort photos into yyyy.mm.dd folders named for the date each photo was taken",
		Description: "Photos are dated from their EXIF capture time, falling back to the file's\n" +
			"modification time. Every photo keeps its original Date Modified timestamp,\n" +
			"so sorting never changes how Finder dates your library.\n\n" +
			"A destination folder whose name begins with a date, such as\n" +
			"\"2024.03.21 Bergen trip\", keeps receiving that day's photos, so folders\n" +
			"you have renamed are left as they are.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    flagSource,
				Aliases: []string{"s"},
				Usage:   "`DIR` to scan for photos (required)",
			},
			&cli.StringFlag{
				Name:    flagDest,
				Aliases: []string{"d"},
				Usage:   "`DIR` to put date folders in (defaults to the source, sorting it in place)",
			},
			&cli.BoolFlag{
				Name:    flagDryRun,
				Aliases: []string{"dryrun", "n"},
				Usage:   "print what would happen without moving anything",
			},
		},
		Action: run,
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	dirs, err := directories(cmd)
	if err != nil {
		return err
	}

	plan, err := buildPlan(dirs)
	if err != nil {
		return err
	}

	report := newReporter(cmd.Writer)
	dryRun := cmd.Bool(flagDryRun)
	report.plan(dirs, plan, dryRun)

	if dryRun {
		report.dryRun()
		return nil
	}

	return apply(ctx, plan, report)
}

// directorySet is where a run reads from and where it writes to.
type directorySet struct {
	source string
	dest   string
}

// sortsInPlace reports whether photos stay in the directory they were found in.
func (d directorySet) sortsInPlace() bool {
	return d.source == d.dest
}

// directories resolves the two flags into the pair of directories to work on.
func directories(cmd *cli.Command) (directorySet, error) {
	if cmd.Args().Len() > 0 {
		return directorySet{}, fmt.Errorf("unexpected argument %q: name directories with --source and --dest",
			cmd.Args().First())
	}

	source := cmd.String(flagSource)
	if source == "" {
		return directorySet{}, errMissingSource
	}
	if err := requireDirectory(source); err != nil {
		return directorySet{}, err
	}

	dest := cmd.String(flagDest)
	if dest == "" {
		return directorySet{source: source, dest: source}, nil
	}

	// The destination is allowed not to exist yet; moving the photos creates it.
	if err := requireDirectoryOrAbsent(dest); err != nil {
		return directorySet{}, err
	}

	return directorySet{source: source, dest: dest}, nil
}

func requireDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is a file, not a directory", path)
	}

	return nil
}

func requireDirectoryOrAbsent(path string) error {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return requireDirectory(path)
}

// buildPlan decides everything up front, without touching a single file.
func buildPlan(dirs directorySet) (grouping.Plan, error) {
	names, err := scan.Files(dirs.source)
	if err != nil {
		return grouping.Plan{}, err
	}

	existing, err := scan.Directories(dirs.dest)
	if err != nil {
		return grouping.Plan{}, err
	}

	planner := grouping.NewPlanner(photodate.NewDefaultResolver(), grouping.FileExists)

	return planner.Build(grouping.Input{
		SourceDir:       dirs.source,
		DestDir:         dirs.dest,
		FileNames:       names,
		ExistingFolders: existing,
	}), nil
}

// apply carries the plan out, moving photos in parallel.
func apply(ctx context.Context, plan grouping.Plan, report *reporter) error {
	if len(plan.Moves) == 0 {
		return nil
	}

	if err := mover.PrepareDirectories(plan.Moves); err != nil {
		return err
	}

	bar := report.startProgress(len(plan.Moves))
	runner := mover.NewRunner(mover.FileMover{}, mover.DefaultWorkers(),
		mover.WithProgress(func(int, int) { bar.Advance() }))

	result := runner.Run(ctx, plan.Moves)
	bar.Finish()
	report.result(result)

	if len(result.Failures) > 0 {
		return fmt.Errorf("%d of %d photos could not be moved", len(result.Failures), len(plan.Moves))
	}

	return nil
}
