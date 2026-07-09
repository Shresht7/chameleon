package main

import "testing"

func TestValidateAndNormalizeColorHex(t *testing.T) {
	tests := []struct {
		name    string
		color   string
		want    string
		wantErr bool
	}{
		{"valid hex with #", "#FF00FF", "#FF00FF", false},
		{"valid hex without #", "00FF00", "#00FF00", false},
		{"invalid hex too short", "#FFF", "", true},
		{"invalid hex too long", "#FFFFFFFF", "", true},
		{"invalid hex non-hex characters", "#GGHHII", "", true},
		{"valid hex lowercase", "#abcdef", "#abcdef", false},
		{"valid hex mixed case", "#AbCdEf", "#AbCdEf", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateAndNormalizeColorHex(tt.color)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateAndNormalizeColorHex(%q) error = %v, wantErr %v", tt.color, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("validateAndNormalizeColorHex(%q) = %q, want %q", tt.color, got, tt.want)
			}
		})
	}
}

func TestGenerateOsc4Sequence(t *testing.T) {
	tests := []struct {
		name     string
		index    int
		colorHex string
		wantSeq  string
		wantErr  bool
	}{
		{"valid index and color", 1, "#FF00FF", "\033]4;1;#FF00FF\033\\", false},
		{"valid index and color without #", 2, "00FF00", "\033]4;2;#00FF00\033\\", false},
		{"invalid index negative", -1, "#FF00FF", "", true},
		{"invalid index too high", 256, "#FF00FF", "", true},
		{"invalid color hex too short", 1, "#FFF", "", true},
		{"invalid color hex too long", 1, "#FFFFFFFF", "", true},
		{"invalid color hex non-hex characters", 1, "#GGHHII", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSeq, err := generateOsc4Sequence(ColorEntry{Index: tt.index, Color: tt.colorHex})
			if (err != nil) != tt.wantErr {
				t.Errorf("generateOsc4Sequence(%v) error = %v, wantErr %v", ColorEntry{Index: tt.index, Color: tt.colorHex}, err, tt.wantErr)
				return
			}
			if gotSeq != tt.wantSeq {
				t.Errorf("generateOsc4Sequence(%v) = %q, want %q", ColorEntry{Index: tt.index, Color: tt.colorHex}, gotSeq, tt.wantSeq)
			}
		})
	}
}
