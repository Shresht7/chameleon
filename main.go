package main

import (
	"fmt"
	"os"
	"os/exec"
)

// The main entrypoint of the repalette command-line tool.
func main() {

	// Parse the command-line arguments for the preview command
	cmdArgs, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "[repalette]:", err)
		os.Exit(2)
	}

	// Run the preview command with the correct arguments
	code, err := runProcess(cmdArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[repalette]:", err)
		os.Exit(1)
	}
	os.Exit(code) // Exit with the returned code

}

// parseArgs finds the `--` separator and returns everything after it as the preview command + args
func parseArgs(args []string) ([]string, error) {

	// Look for the `--` separator in the command-line arguments
	for i, arg := range args {
		if arg == "--" {
			// If found, return everything after it as the preview command and its arguments
			rest := args[i+1:]
			if len(rest) == 0 {
				return nil, fmt.Errorf("no preview command after --")
			}
			return rest, nil
		}
	}
	// If no `--` separator is found, return an error indicating the correct usage
	return nil, fmt.Errorf("usage: repalette -- <cmd> [args...]")

}

// Spawns cmdArgs[0] with cmdArgs[1:] as its arguments
func runProcess(cmdArgs []string) (int, error) {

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
	return 1, err

}
