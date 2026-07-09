package main

import "testing"

func TestValidateAndNormalizeColorHex(t *testing.T) {
	testCases := []struct {
		desc    string
		color   string
		want    string
		wantErr bool
	}{
		{"valid hex with #", "#3e92ed", "#3e92ed", false},
		{"valid hex without #", "ff9e17", "#ff9e17", false},
		{"invalid hex too short", "#FFF", "", true},
		{"invalid hex too long", "#FFFFFFFF", "", true},
		{"invalid hex non-hex characters", "#GGHHII", "", true},
		{"valid hex lowercase", "#abcdef", "#abcdef", false},
		{"valid hex mixed case", "#AbCdEf", "#AbCdEf", false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.desc, func(t *testing.T) {
			got, err := validateAndNormalizeColorHex(testCase.color)
			if (err != nil) != testCase.wantErr {
				t.Errorf("validateAndNormalizeColorHex(%q) error = %v, wantErr %v", testCase.color, err, testCase.wantErr)
				return
			}
			if got != testCase.want {
				t.Errorf("validateAndNormalizeColorHex(%q) = %q, want %q", testCase.color, got, testCase.want)
			}
		})
	}
}

func TestGenerateOsc4Sequence(t *testing.T) {
	testCases := []struct {
		desc    string
		colors  []ColorEntry
		want    string
		wantErr bool
	}{
		{
			desc: "valid color",
			colors: []ColorEntry{
				{Index: 0, Color: "#000000"},
			},
			want:    "\033]4;0;#000000\033\\",
			wantErr: false,
		},
		{
			desc: "valid colors",
			colors: []ColorEntry{
				{Index: 0, Color: "#000000"},
				{Index: 1, Color: "#a12020"},
				{Index: 2, Color: "#3555d4"},
				{Index: 3, Color: "#ffffff"},
			},
			want:    "\033]4;0;#000000;1;#a12020;2;#3555d4;3;#ffffff\033\\",
			wantErr: false,
		},
		{
			desc:    "empty color list",
			colors:  []ColorEntry{},
			want:    "",
			wantErr: false,
		},
		{
			desc: "invalid color index (overflow)",
			colors: []ColorEntry{
				{Index: 256, Color: "#000000"},
			},
			want:    "",
			wantErr: true,
		},
		{
			desc: "invalid color index (negative)",
			colors: []ColorEntry{
				{Index: -1, Color: "#000000"},
			},
			want:    "",
			wantErr: true,
		},
		{
			desc: "invalid color hex",
			colors: []ColorEntry{
				{Index: 0, Color: "#GGHHII"},
			},
			want:    "",
			wantErr: true,
		},
		{
			desc: "invalid color hex (short)",
			colors: []ColorEntry{
				{Index: 0, Color: "#FFF"},
			},
			want:    "",
			wantErr: true,
		},
		{
			desc: "invalid color hex (long)",
			colors: []ColorEntry{
				{Index: 0, Color: "#FFFFFFFF"},
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.desc, func(t *testing.T) {
			got, err := generateOsc4Sequence(testCase.colors...)
			if (err != nil) != testCase.wantErr {
				t.Errorf("generateOsc4Sequence(%v) error = %v, wantErr %v", testCase.colors, err, testCase.wantErr)
				return
			}
			if got != testCase.want {
				t.Errorf("generateOsc4Sequence(%v) = %q, want %q", testCase.colors, got, testCase.want)
			}
		})
	}
}
