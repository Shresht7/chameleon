package main

import (
	"os"
	"os/exec"
)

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
