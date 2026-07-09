package main

import (
	"fmt"
	"os"
	"os/exec"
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
		resetPalette() // Reset the terminal palette to default colors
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

// Spawns cmdArgs[0] with cmdArgs[1:] as its arguments
func runPreview(cmdArgs []string) (int, error) {
	if len(cmdArgs) == 0 {
		return exitUsage, fmt.Errorf("no preview command after --")
	}

	// TODO: Add logic here to read the palette from a file and/or command-line args and update the terminal palette
	// for now, just update cyan to a bright orange color as a proof of concept
	if err := setPaletteColor(6, "#FF8800"); err != nil {
		return exitError, err
	}

	// Create the command to run and set its standard input/output/error to the current process
	// This allows the child process to interact with the terminal as if it were run directly by the user
	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command and wait for it to finish
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}

	// If the cmd ran but exited with non-zero code, extract its real exit code instead of
	// treating it as a repalette level error
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), nil
	}

	// Something else went wrong (e.g. cmd not found)
	return exitError, err

}
