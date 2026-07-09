package main

import "fmt"

const version = "0.1.0"

const help = `chameleon

change the terminal colors on a whim

usage: chameleon <subcommand> [args...]

Commands:
	apply   		Apply the colors from the specified palette file
	restore   		Restore colors to default or from the specified palette file
	watch   		Watch the palette file for changes and run the specified command with applied colors

Options:
	-h, --help		Show this help message
	-v, --version	Show the version of chameleon

Examples:
	chameleon apply palette.json
	chameleon restore
	chameleon restore palette.json
	chameleon watch palette.json
	chameleon watch palette.json -- my_command arg1 arg2`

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

type Args struct {
	program     string   // The program name (e.g., "chameleon")
	subcommand  string   // The subcommand to execute (e.g., "apply", "restore", "watch")
	paletteFile string   // The path to the palette file
	cmdArgs     []string // The command and its arguments to run after the `--` separator
	help        bool     // Flag to indicate if help was requested
	version     bool     // Flag to indicate if version info was requested
}

// parseArgs parses command-line arguments into the args struct
func parseArgs(argv []string) (Args, error) {
	parsed := Args{program: "chameleon"}
	if len(argv) > 0 {
		parsed.program = argv[0]
	}

	if len(argv) < 2 {
		parsed.help = true
		return parsed, nil
	}

	// Scan for flags
	for _, a := range argv[1:] {
		if a == "-h" || a == "--help" {
			parsed.help = true
		}
		if a == "-v" || a == "--version" {
			parsed.version = true
		}
	}

	// First positional arg is a flag, not a subcommand
	if argv[1] == "-h" || argv[1] == "--help" || argv[1] == "-v" || argv[1] == "--version" {
		return parsed, nil
	}

	parsed.subcommand = argv[1]

	switch parsed.subcommand {
	case "apply":
		if len(argv) < 3 {
			return Args{}, fmt.Errorf("'apply' requires a palette path")
		}
		if len(argv) > 3 {
			return Args{}, fmt.Errorf("unexpected arguments after 'apply': %v", argv[3:])
		}
		parsed.paletteFile = argv[2]

	case "restore":
		if len(argv) >= 3 && argv[2] != "." {
			parsed.paletteFile = argv[2]
		}
		if len(argv) > 3 {
			return Args{}, fmt.Errorf("unexpected arguments after 'restore': %v", argv[3:])
		}

	case "watch":
		if len(argv) < 3 {
			return Args{}, fmt.Errorf("'watch' requires a palette path")
		}
		parsed.paletteFile = argv[2]

		splitIndex := -1
		for i := 3; i < len(argv); i++ {
			if argv[i] == "--" {
				splitIndex = i
				break
			}
		}

		if splitIndex == -1 {
			if len(argv) > 3 {
				return Args{}, fmt.Errorf("unexpected arguments: %v", argv[3:])
			}
		} else {
			if splitIndex > 3 {
				return Args{}, fmt.Errorf("unexpected arguments before --: %v", argv[3:splitIndex])
			}
			if len(argv) <= splitIndex+1 {
				return Args{}, fmt.Errorf("missing command after --")
			}
			parsed.cmdArgs = argv[splitIndex+1:]
		}

	default:
		return Args{}, fmt.Errorf("unknown command: %s", parsed.subcommand)
	}

	return parsed, nil
}
