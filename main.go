package main

import (
	"fmt"
	"os"

	"github.com/Shresht7/chameleon/palette"
)

const (
	exitSuccess = 0 // Exit code for successful execution
	exitError   = 1 // Exit code for general errors
	exitUsage   = 2 // Exit code for usage errors (e.g., missing arguments)
)

// ----
// MAIN
// ----

// The main entrypoint of the chameleon command-line tool
func main() {

	// Parse command-line arguments
	args, err := parseArgs(os.Args)
	if err != nil {
		printError(err)
		os.Exit(exitUsage)
	}

	// Run the main logic of the program with the parsed arguments
	code, err := run(&args)
	if err != nil {
		printError(err)
	}

	// Exit with the appropriate exit code based on the execution result
	os.Exit(code)

}

// ---
// RUN
// ---

// run executes the main logic of the program based on the provided arguments
func run(args *Args) (int, error) {

	// If the help flag is set, print the help message and exit successfully
	if args.help {
		printHelp()
		return exitSuccess, nil
	}

	// If the version flag is set, print the version and exit successfully
	if args.version {
		printVersion()
		return exitSuccess, nil
	}

	// Dispatch based on the subcommand provided by the user
	switch args.subcommand {

	// Apply the palette colors to the terminal
	case "apply":
		return apply(args)

	case "restore":
		return restore(args)

	case "watch":
		// TODO: read palette file, apply colors, spawn child + fsnotify reload
		fmt.Println("[chameleon]: watch: UNIMPLEMENTED")
		return exitSuccess, nil

	default:
		fmt.Fprintln(os.Stderr, "[chameleon]: unknown subcommand:", args.subcommand)
		fmt.Fprintln(os.Stderr, help)
		return exitUsage, nil

	}
}

// --------
// COMMANDS
// --------

// apply reads the palette file and applies the colors to the terminal
func apply(args *Args) (int, error) {
	// Parse the palette file to get the color mappings
	colors, err := palette.ParsePaletteFile(args.palettePath)
	if err != nil {
		return exitError, err
	}
	// Emit the OSC 4 sequences to set the colors in the terminal
	if err := palette.SetPaletteColor(colors...); err != nil {
		return exitError, err
	}
	return exitSuccess, nil
}

// restore restores the terminal colors to their default values
func restore(args *Args) (int, error) {
	// If no palette file is provided, emit OSC 104 to restore all colors to default
	if args.palettePath == "" {
		if err := palette.RestorePalette(); err != nil {
			return exitError, err
		}
		return exitSuccess, nil
	}

	// If a palette file is provided, read it and emit OSC 104 only for those colors
	colors, err := palette.ParsePaletteFile(args.palettePath)
	if err != nil {
		return exitError, err
	}

	indices := make([]int, len(colors))
	for idx, clr := range colors {
		indices[idx] = clr.Index
	}

	if err := palette.RestorePalette(indices...); err != nil {
		return exitError, err
	}

	return exitSuccess, nil
}

// -------
// HELPERS
// -------

// printError prints the error message to stderr in red color
func printError(err error) {
	// TODO: Should probably respect NO_COLOR and detect if stderr is a terminal before printing color codes
	fmt.Fprintf(os.Stderr, "\x1b[31m[error]: %v\x1b[0m\n", err)
}
