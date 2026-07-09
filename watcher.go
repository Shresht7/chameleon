package main

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/Shresht7/chameleon/palette"
	"github.com/fsnotify/fsnotify"
)

// Debounce duration for file write events
const debounceDuration = 100 * time.Millisecond

// Applies a palette, spawns a child process, and watches the palette
// file for changes. hot-reloading the palette colors when the file is modified.
func runWatch(filepath string, cmdArgs []string) (int, error) {

	// Set up a file watcher to watch for changes in the palette file
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return exitError, err
	}
	defer watcher.Close()

	// Track the palette file for changes
	if err := watcher.Add(filepath); err != nil {
		return exitError, err
	}

	// Set up signal handling for graceful shutdown on SIGINT or SIGTERM
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	// Conditionally spawn the child process
	var child *exec.Cmd
	var done chan int
	if len(cmdArgs) > 0 {
		child, err = StartProcess(cmdArgs)
		if err != nil {
			return exitError, err
		}
		done = make(chan int, 1)
		go func() {
			code, _ := WaitProcess(child)
			done <- code
		}()
	}

	// Debounce timer for file write events
	var debounce *time.Timer

	// Restore the original palette when the program exits
	defer palette.RestorePalette()

	// Main event loop to handle signals, child process exit, and file events
	for {
		select {

		// Handle termination signals
		case <-sigChan:
			if child != nil {
				child.Process.Kill()
			}
			return exitSuccess, nil

		// Handle child process exit
		case code := <-done:
			return code, nil

		// Handle file events
		case event := <-watcher.Events:
			if event.Op&(fsnotify.Write|fsnotify.Create) != 0 {

				// If a debounce timer is already running, stop it
				if debounce != nil {
					debounce.Stop()
				}

				// Start a new debounce timer to handle the file event after the specified duration
				debounce = time.AfterFunc(debounceDuration, func() {
					reloadPalette(filepath)
				})

			}

		// Handle file watcher errors
		case err := <-watcher.Errors:
			if err != nil {
				return exitError, err
			}

		}
	}

}

// reloadPalette reads the palette file and re-applies the colors to the terminal
func reloadPalette(file string) {
	colors, err := palette.ParsePaletteFile(file)
	if err != nil {
		return
	}
	palette.SetPaletteColor(colors...)
}

// -------
// HELPERS
// -------

// StartProcess starts a command and returns immediately
func StartProcess(cmdArgs []string) (*exec.Cmd, error) {

	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	return cmd, nil

}

// WaitProcess waits for a command to finish and returns its exit code
func WaitProcess(cmd *exec.Cmd) (int, error) {

	err := cmd.Wait()
	if err == nil {
		return 0, nil
	}
	//
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), nil
	}

	return exitError, err

}
