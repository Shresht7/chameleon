package main

import (
	"fmt"
	"os"
)

const (
	exitSuccess = 0 // Exit code for successful execution
	exitError   = 1 // Exit code for general errors
	exitUsage   = 2 // Exit code for usage errors (e.g., missing arguments)
)

// The main entrypoint of the chameleon command-line tool
func main() {
	code := run() // Run the main logic and get the exit code
	os.Exit(code) // Exit with the returned code
}

func run() int {

	// Parse the command-line arguments
	args, err := parseArgs(os.Args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\x1b[31m[error]: %v\x1b[0m\n\n", err)
		fmt.Fprintln(os.Stderr, help)
		return exitUsage
	}

	// If the help flag is set, print the help message and exit successfully
	if args.help {
		printHelp()
		return exitSuccess
	}

	// If the version flag is set, print the version and exit successfully
	if args.version {
		printVersion()
		return exitSuccess
	}

	// Dispatch based on the subcommand provided by the user
	switch args.subcommand {

	// Apply the palette colors to the terminal
	case "apply":
		return apply(&args)

	case "restore":
		// TODO: if palette file is provided, read it
		// and emit OSC 104 for those colors, else emit OSC 104 to restore everything
		fmt.Println("[chameleon]: restore: UNIMPLEMENTED")
		return exitSuccess

	case "watch":
		// TODO: read palette file, apply colors, spawn child + fsnotify reload
		fmt.Println("[chameleon]: watch: UNIMPLEMENTED")
		return exitSuccess

	default:
		fmt.Fprintln(os.Stderr, "[chameleon]: unknown subcommand:", args.subcommand)
		fmt.Fprintln(os.Stderr, help)
		return exitUsage

	}
}

// apply reads the palette file and applies the colors to the terminal
func apply(args *Args) int {
	// Parse the palette file to get the color mappings
	colors, err := parsePaletteFile(args.palettePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\x1b[31m[error]: %v\x1b[0m\n", err)
		return exitError
	}
	// Emit the OSC 4 sequences to set the colors in the terminal
	if err := setPaletteColor(colors...); err != nil {
		fmt.Fprintf(os.Stderr, "\x1b[31m[error]: %v\x1b[0m\n", err)
		return exitError
	}
	return exitSuccess
}
