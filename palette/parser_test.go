package palette

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePaletteFile(t *testing.T) {
	t.Run("valid JSON file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.json")
		if err := os.WriteFile(path, []byte(`{"red":"#FF0000","6":"#00FFFF"}`), 0644); err != nil {
			t.Fatal(err)
		}

		colors, err := ParsePaletteFile(path)
		if err != nil {
			t.Fatalf("ParsePaletteFile(%q) unexpected error: %v", path, err)
		}

		got := make(map[int]string)
		for _, c := range colors {
			got[c.Index] = c.Color
		}
		want := map[int]string{1: "#FF0000", 6: "#00FFFF"}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("ParsePaletteFile(%q)[%d] = %q, want %q", path, k, got[k], v)
			}
		}
	})

	t.Run("file not found", func(t *testing.T) {
		_, err := ParsePaletteFile("nonexistent.json")
		if err == nil {
			t.Fatal("expected error for nonexistent file")
		}
	})

	t.Run("unsupported extension", func(t *testing.T) {
		_, err := ParsePaletteFile("palette.what")
		if err == nil {
			t.Fatal("expected error for unsupported extension")
		}
	})
}
