package main

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		want    Args
		wantErr bool
	}{
		// apply
		{
			name: "apply with palette file",
			argv: []string{"chameleon", "apply", "palette.json"},
			want: Args{program: "chameleon", subcommand: "apply", paletteFile: "palette.json"},
		},
		{
			name:    "apply missing palette path",
			argv:    []string{"chameleon", "apply"},
			wantErr: true,
		},
		{
			name:    "apply extra args",
			argv:    []string{"chameleon", "apply", "palette.json", "extra"},
			wantErr: true,
		},

		// restore
		{
			name: "restore with no args resets all",
			argv: []string{"chameleon", "restore"},
			want: Args{program: "chameleon", subcommand: "restore"},
		},
		{
			name: "restore with dot resets all",
			argv: []string{"chameleon", "restore", "."},
			want: Args{program: "chameleon", subcommand: "restore"},
		},
		{
			name: "restore with palette file resets specific colors",
			argv: []string{"chameleon", "restore", "palette.json"},
			want: Args{program: "chameleon", subcommand: "restore", paletteFile: "palette.json"},
		},
		{
			name:    "restore extra args",
			argv:    []string{"chameleon", "restore", "palette.json", "extra"},
			wantErr: true,
		},

		// watch
		{
			name: "watch standalone",
			argv: []string{"chameleon", "watch", "palette.json"},
			want: Args{program: "chameleon", subcommand: "watch", paletteFile: "palette.json"},
		},
		{
			name: "watch with command",
			argv: []string{"chameleon", "watch", "palette.json", "--", "htop"},
			want: Args{program: "chameleon", subcommand: "watch", paletteFile: "palette.json", cmdArgs: []string{"htop"}},
		},
		{
			name: "watch with command and args",
			argv: []string{"chameleon", "watch", "palette.json", "--", "ls", "-la"},
			want: Args{program: "chameleon", subcommand: "watch", paletteFile: "palette.json", cmdArgs: []string{"ls", "-la"}},
		},
		{
			name:    "watch missing palette path",
			argv:    []string{"chameleon", "watch"},
			wantErr: true,
		},
		{
			name:    "watch extra args before --",
			argv:    []string{"chameleon", "watch", "palette.json", "extra"},
			wantErr: true,
		},
		{
			name:    "watch missing command after --",
			argv:    []string{"chameleon", "watch", "palette.json", "--"},
			wantErr: true,
		},

		// help flag
		{
			name: "help flag (short)",
			argv: []string{"chameleon", "-h"},
			want: Args{program: "chameleon", help: true},
		},
		{
			name: "help flag (long)",
			argv: []string{"chameleon", "--help"},
			want: Args{program: "chameleon", help: true},
		},

		// version flag
		{
			name: "version flag (short)",
			argv: []string{"chameleon", "-v"},
			want: Args{program: "chameleon", version: true},
		},
		{
			name: "version flag (long)",
			argv: []string{"chameleon", "--version"},
			want: Args{program: "chameleon", version: true},
		},

		// error cases
		{
			name: "no subcommand shows help",
			argv: []string{"chameleon"},
			want: Args{program: "chameleon", help: true},
		},
		{
			name: "empty argv shows help",
			argv: []string{},
			want: Args{program: "chameleon", help: true},
		},
		{
			name:    "unknown subcommand",
			argv:    []string{"chameleon", "invalid"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.argv)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseArgs(%v) = nil error, want error", tt.argv)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%v) unexpected error: %v", tt.argv, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseArgs(%v) = %+v, want %+v", tt.argv, got, tt.want)
			}
		})
	}
}
