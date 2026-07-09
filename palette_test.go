package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ----------
// SET: OSC 4
// ----------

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

// ----------------
// RESTORE: OSC 104
// ----------------

func TestGenerateOsc104Sequence(t *testing.T) {
	testCases := []struct {
		desc    string
		indices []int
		want    string
		wantErr bool
	}{
		{"reset all colors", []int{}, "\033]104\033\\", false},
		{"reset one specific color", []int{0}, "\033]104;0\033\\", false},
		{"reset multiple specific colors", []int{0, 1, 2}, "\033]104;0;1;2\033\\", false},
		{"invalid color index (overflow)", []int{256}, "", true},
		{"invalid color index (negative)", []int{-1}, "", true},
		{"mixed valid and invalid indices", []int{0, 256}, "", true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.desc, func(t *testing.T) {
			got, err := generateOsc104Sequence(testCase.indices...)
			if (err != nil) != testCase.wantErr {
				t.Errorf("generateOsc104Sequence(%v) error = %v, wantErr %v", testCase.indices, err, testCase.wantErr)
				return
			}
			if got != testCase.want {
				t.Errorf("generateOsc104Sequence(%v) = %q, want %q", testCase.indices, got, testCase.want)
			}
		})
	}
}

// ----------------
// HELPER FUNCTIONS
// ----------------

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

func TestResolveIndex(t *testing.T) {
	tests := []struct {
		desc    string
		key     string
		want    int
		wantErr bool
	}{
		{"named color lowercase", "red", 1, false},
		{"named color uppercase", "CYAN", 6, false},
		{"named color mixed case", "BrightGreen", 10, false},
		{"bright named color", "brightwhite", 15, false},
		{"numeric index low", "0", 0, false},
		{"numeric index mid", "128", 128, false},
		{"numeric index high", "255", 255, false},
		{"unknown key", "octarine", 0, true},
		{"negative number", "-1", 0, true},
		{"overflow number", "256", 0, true},
		{"empty string", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			got, err := resolveIndex(tt.key)
			if tt.wantErr {
				if err == nil {
					t.Errorf("resolveIndex(%q) = %d, nil; want error", tt.key, got)
				}
				return
			}
			if err != nil {
				t.Errorf("resolveIndex(%q) unexpected error: %v", tt.key, err)
				return
			}
			if got != tt.want {
				t.Errorf("resolveIndex(%q) = %d, want %d", tt.key, got, tt.want)
			}
		})
	}
}

// -----------
// JSON PARSER
// -----------

func TestJSONParserParse(t *testing.T) {
	parser := JSONParser{}

	tests := []struct {
		desc    string
		input   string
		want    []ColorEntry
		wantErr bool
	}{
		{
			desc:  "numeric keys",
			input: `{"0":"#000000","1":"#FF0000"}`,
			want:  []ColorEntry{{Index: 0, Color: "#000000"}, {Index: 1, Color: "#FF0000"}},
		},
		{
			desc:  "named color keys",
			input: `{"red":"#FF0000","blue":"#0000FF"}`,
			want:  []ColorEntry{{Index: 1, Color: "#FF0000"}, {Index: 4, Color: "#0000FF"}},
		},
		{
			desc:  "mixed named and numeric",
			input: `{"red":"#FF0000","6":"#00FFFF","brightgreen":"#00FF00"}`,
			want:  []ColorEntry{{Index: 1, Color: "#FF0000"}, {Index: 6, Color: "#00FFFF"}, {Index: 10, Color: "#00FF00"}},
		},
		{
			desc:  "hex without hash",
			input: `{"1":"FF0000"}`,
			want:  []ColorEntry{{Index: 1, Color: "#FF0000"}},
		},
		{
			desc:    "malformed JSON",
			input:   `{bad`,
			wantErr: true,
		},
		{
			desc:    "invalid hex color",
			input:   `{"1":"#XYZXYZ"}`,
			wantErr: true,
		},
		{
			desc:    "index out of range",
			input:   `{"256":"#000000"}`,
			wantErr: true,
		},
		{
			desc:    "non-numeric key",
			input:   `{"foo":"#000000"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			got, err := parser.Parse(r)
			if tt.wantErr {
				if err == nil {
					t.Errorf("JSONParser.Parse(%q) = %v, nil; want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Errorf("JSONParser.Parse(%q) unexpected error: %v", tt.input, err)
				return
			}

			gotMap := make(map[int]string, len(got))
			for _, c := range got {
				gotMap[c.Index] = c.Color
			}
			wantMap := make(map[int]string, len(tt.want))
			for _, c := range tt.want {
				wantMap[c.Index] = c.Color
			}
			if !reflect.DeepEqual(gotMap, wantMap) {
				t.Errorf("JSONParser.Parse(%q) = %v, want %v", tt.input, gotMap, wantMap)
			}
		})
	}
}

// ------------------
// PARSE PALETTE FILE
// ------------------

func TestParsePaletteFile(t *testing.T) {
	t.Run("valid JSON file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.json")
		if err := os.WriteFile(path, []byte(`{"red":"#FF0000","6":"#00FFFF"}`), 0644); err != nil {
			t.Fatal(err)
		}

		colors, err := parsePaletteFile(path)
		if err != nil {
			t.Fatalf("parsePaletteFile(%q) unexpected error: %v", path, err)
		}

		got := make(map[int]string)
		for _, c := range colors {
			got[c.Index] = c.Color
		}
		want := map[int]string{1: "#FF0000", 6: "#00FFFF"}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("parsePaletteFile(%q)[%d] = %q, want %q", path, k, got[k], v)
			}
		}
	})

	t.Run("file not found", func(t *testing.T) {
		_, err := parsePaletteFile("nonexistent.json")
		if err == nil {
			t.Fatal("expected error for nonexistent file")
		}
	})

	t.Run("unsupported extension", func(t *testing.T) {
		_, err := parsePaletteFile("palette.what")
		if err == nil {
			t.Fatal("expected error for unsupported extension")
		}
	})
}
