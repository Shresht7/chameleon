package main

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		want    args
		wantErr bool
	}{
		// apply
		{
			name: "apply with palette file",
			argv: []string{"chameleon", "apply", "palette.json"},
			want: args{program: "chameleon", subcommand: "apply", palettePath: "palette.json"},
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
			want: args{program: "chameleon", subcommand: "restore"},
		},
		{
			name: "restore with dot resets all",
			argv: []string{"chameleon", "restore", "."},
			want: args{program: "chameleon", subcommand: "restore"},
		},
		{
			name: "restore with palette file resets specific colors",
			argv: []string{"chameleon", "restore", "palette.json"},
			want: args{program: "chameleon", subcommand: "restore", palettePath: "palette.json"},
		},
		{
			name:    "restore extra args",
			argv:    []string{"chameleon", "restore", "palette.json", "extra"},
			wantErr: true,
		},

		// watch
		{
			name: "watch standalone (no command)",
			argv: []string{"chameleon", "watch", "palette.json"},
			want: args{program: "chameleon", subcommand: "watch", palettePath: "palette.json"},
		},
		{
			name: "watch with command",
			argv: []string{"chameleon", "watch", "palette.json", "--", "htop"},
			want: args{program: "chameleon", subcommand: "watch", palettePath: "palette.json", cmdArgs: []string{"htop"}},
		},
		{
			name: "watch with command and args",
			argv: []string{"chameleon", "watch", "palette.json", "--", "ls", "-la"},
			want: args{program: "chameleon", subcommand: "watch", palettePath: "palette.json", cmdArgs: []string{"ls", "-la"}},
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

		// help flag
		{
			name: "help flag (short)",
			argv: []string{"chameleon", "-h"},
			want: args{program: "chameleon", help: true},
		},
		{
			name: "help flag (long)",
			argv: []string{"chameleon", "--help"},
			want: args{program: "chameleon", help: true},
		},

		// version flag
		{
			name: "version flag (short)",
			argv: []string{"chameleon", "-v"},
			want: args{program: "chameleon", version: true},
		},
		{
			name: "version flag (long)",
			argv: []string{"chameleon", "--version"},
			want: args{program: "chameleon", version: true},
		},

		// error cases
		{
			name: "no subcommand shows help",
			argv: []string{"chameleon"},
			want: args{program: "chameleon", help: true},
		},
		{
			name: "empty argv shows help",
			argv: []string{},
			want: args{program: "chameleon", help: true},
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
