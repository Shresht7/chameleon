package palette

import (
	"fmt"
	"strconv"
	"strings"
)

// -----------
// COLOR ENTRY
// -----------

// ColorEntry represents a color palette entry with an index (0-255) and a color in hex format ("#RRGGBB")
type ColorEntry struct {
	Index int    // The color palette index (0-255)
	Color string // The color in hex format (e.g., "#RRGGBB")
}

// ------------
// NAMED COLORS
// ------------

// Named colors mapping to their corresponding palette indices
var namedColors = map[string]int{
	"black":         0,
	"red":           1,
	"green":         2,
	"yellow":        3,
	"blue":          4,
	"magenta":       5,
	"cyan":          6,
	"white":         7,
	"brightblack":   8,
	"brightred":     9,
	"brightgreen":   10,
	"brightyellow":  11,
	"brightblue":    12,
	"brightmagenta": 13,
	"brightcyan":    14,
	"brightwhite":   15,
}

// ----------------
// HELPER FUNCTIONS
// ----------------

// Resolves a color key (either a named color or a numeric index) to its corresponding palette index (0-255)
func resolveIndex(key string) (int, error) {
	key = strings.ToLower(key) // Normalize the key to lowercase for case-insensitive matching

	// Check if the key is a named color and return its corresponding index
	if index, ok := namedColors[key]; ok {
		return index, nil
	}

	// If the key is not a named color, attempt to parse it as a numeric index between 0 and 255
	index, err := strconv.Atoi(key)
	if err != nil {
		return 0, fmt.Errorf("invalid palette key %q: must be a named color or number (0-255)", key)
	}
	if index < 0 || index > 255 {
		return 0, fmt.Errorf("invalid palette index %d: must be between 0 and 255", index)
	}

	// Return the resolved index if valid
	return index, nil

}
