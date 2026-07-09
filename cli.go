package main

import (
	"fmt"
	"slices"
)

const version = "0.1.0"

const help = `chameleon

change the terminal colors on a whim

usage: chameleon <subcommand> -- <cmd> [args...]

Commands:
	apply   		Apply the colors from the specified palette file
	restore   		Restore colors to default or from the specified palette file
	watch   		Watch the palette file for changes and run the specified command with applied colors

Options:
	-h, --help		Show this help message
	-v, --version	Show the version of chameleon
	
Notes:
	-- is used to separate the palette file from the command to run. For example:
		chameleon watch palette.json -- my_command arg1 arg2 ...`

// Prints the help message to stdout
func printHelp() {
	fmt.Println(help)
}

// Prints the version of the chameleon tool to stdout
func printVersion() {
	fmt.Printf("v%s\n", version)
}

// ----
// ARGS
// ----

type args struct {
	program     string   // The program name (e.g., "chameleon")
	subcommand  string   // The subcommand to execute (e.g., "apply", "restore", "watch")
	palettePath string   // The path to the palette file
	cmdArgs     []string // The command and its arguments to run after the `--` separator
	help        bool     // Flag to indicate if help was requested
	version     bool     // Flag to indicate if version info was requested
}

// parseArgs parses command-line arguments into the args struct
func parseArgs(argv []string) (args, error) {
	if len(argv) < 2 {
		return args{}, fmt.Errorf("missing subcommand")
	}

	parsed := args{program: argv[0], subcommand: argv[1]}

	if slices.Contains(argv, "-h") || slices.Contains(argv, "--help") {
		parsed.help = true
	}

	if slices.Contains(argv, "-v") || slices.Contains(argv, "--version") {
		parsed.version = true
	}

	switch parsed.subcommand {
	case "apply":
		if len(argv) < 3 {
			return args{}, fmt.Errorf("missing palette path")
		}
		if len(argv) > 3 {
			return args{}, fmt.Errorf("unexpected arguments: %v", argv[3:])
		}
		parsed.palettePath = argv[2]

	case "restore":
		if len(argv) >= 3 && argv[2] != "." {
			parsed.palettePath = argv[2]
		}
		if len(argv) > 3 {
			return args{}, fmt.Errorf("unexpected arguments: %v", argv[3:])
		}

	case "watch":
		if len(argv) < 3 {
			return args{}, fmt.Errorf("missing palette path")
		}
		parsed.palettePath = argv[2]

		splitIndex := -1
		for i := 3; i < len(argv); i++ {
			if argv[i] == "--" {
				splitIndex = i
				break
			}
		}
		if splitIndex != -1 {
			parsed.cmdArgs = argv[splitIndex+1:]
		} else if len(argv) > 3 {
			return args{}, fmt.Errorf("unexpected arguments: %v", argv[3:])
		}

	default:
		return args{}, fmt.Errorf("unknown subcommand: %s", parsed.subcommand)
	}

	return parsed, nil
}
