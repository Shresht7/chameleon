package main

import "fmt"

const usage = "usage: repalette -- <cmd> [args...]\n\trepalette reset"

type args struct {
	program    string   // The program name (e.g., "repalette")
	subcommand string   // The subcommand to execute (e.g., "reset" or "--")
	cmdArgs    []string // The command and its arguments to run after the `--` separator
}

// parseArgs finds the `--` separator and returns everything after it as the preview command + args
func parseArgs(argv []string) (args, error) {
	if len(argv) < 2 {
		return args{}, fmt.Errorf("missing subcommand or preview command after --")
	}

	parsedArgs := args{program: argv[0]} // Initialize the args struct with the program name
	parsedArgs.subcommand = argv[1]      // Set the subcommand
	parsedArgs.cmdArgs = argv[2:]        // Set the command and its arguments

	return parsedArgs, nil
}
