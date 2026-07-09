package palette

import "testing"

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
