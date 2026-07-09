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

// The main entrypoint of the repalette command-line tool
func main() {
	code := run() // Run the main logic and get the exit code
	os.Exit(code) // Exit with the returned code
}

func run() int {

	// Parse the command-line arguments
	args, err := parseArgs(os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[repalette]:", err)
		fmt.Fprintln(os.Stderr, usage)
		return exitUsage
	}

	// Dispatch based on the subcommand provided by the user
	switch args.subcommand {

	case "reset":
		restorePalette() // Reset the terminal palette to default colors
		return exitSuccess

	case "--":
		code, err := runPreview(args.cmdArgs) // Run the preview command with the remaining arguments
		if err != nil {
			fmt.Fprintln(os.Stderr, "[repalette]:", err)
			return exitError
		}
		return code

	default:
		fmt.Fprintln(os.Stderr, "[repalette]: unknown subcommand:", args.subcommand)
		fmt.Fprintln(os.Stderr, usage)
		return exitUsage

	}
}
