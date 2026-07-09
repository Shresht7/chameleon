package palette

import (
	"fmt"
	"strconv"
	"strings"
)

// Validates that the given color hex string is a valid 6-digit hex color (e.g., "#RRGGBB" or "RRGGBB")
func validateAndNormalizeColorHex(colorHex string) (string, error) {

	// Remove leading '#' if present
	colorHex = strings.TrimPrefix(colorHex, "#")

	// Check if the color hex string has exactly 6 characters
	if len(colorHex) != 6 {
		return "", fmt.Errorf("invalid color hex: %s", colorHex)
	}

	// Validate that we actually have hex-digits. OSC 4  will silently ignore invalid colors
	// but it's better to fail loudly here
	if _, err := strconv.ParseUint(colorHex, 16, 32); err != nil {
		return "", fmt.Errorf("invalid color hex %q: %w", colorHex, err)
	}

	return fmt.Sprintf("#%s", colorHex), nil
}
