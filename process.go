package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Shresht7/chameleon/palette"
)

// Spawns cmdArgs[0] with cmdArgs[1:] as its arguments
func runPreview(cmdArgs []string) (int, error) {
	if len(cmdArgs) == 0 {
		return exitUsage, fmt.Errorf("no preview command after --")
	}

	// TODO: Add logic here to read the palette from a file and/or command-line args and update the terminal palette
	// for now, just update cyan to a bright orange color as a proof of concept
	if err := palette.SetPaletteColor(palette.ColorEntry{Index: 6, Color: "#FF8800"}); err != nil {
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
	// treating it as a chameleon level error
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), nil
	}

	// Something else went wrong (e.g. cmd not found)
	return exitError, err

}
