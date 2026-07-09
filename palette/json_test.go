package palette

import (
	"reflect"
	"strings"
	"testing"
)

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
