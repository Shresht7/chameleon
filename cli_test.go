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
		{
			name: "reset subcommand",
			argv: []string{"chameleon", "reset"},
			want: args{program: "chameleon", subcommand: "reset", cmdArgs: []string{}},
		},
		{
			name: "preview command",
			argv: []string{"chameleon", "--", "htop"},
			want: args{program: "chameleon", subcommand: "--", cmdArgs: []string{"htop"}},
		},
		{
			name: "preview command with args",
			argv: []string{"chameleon", "--", "bash", "-c", "echo hi"},
			want: args{program: "chameleon", subcommand: "--", cmdArgs: []string{"bash", "-c", "echo hi"}},
		},
		{
			name:    "no subcommand",
			argv:    []string{"chameleon"},
			wantErr: true,
		},
		{
			name:    "empty argv",
			argv:    []string{},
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
