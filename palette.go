package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	oscStart = "\033]4"   // Start of the OSC 4 sequence
	oscEnd   = "\033\\"   // End of the OSC 4 sequence
	osc104   = "\033]104" // Start of the OSC 104 sequence
)

// ColorEntry represents a color palette entry with an index (0-255) and a color in hex format ("#RRGGBB")
type ColorEntry struct {
	Index int    // The color palette index (0-255)
	Color string // The color in hex format (e.g., "#RRGGBB")
}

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

// ----------
// SET: OSC 4
// ----------

// Emits a OSC 4 sequence to remap the given colors
//
// Reference: https://ghostty.org/docs/vt/osc/4
func setPaletteColor(colors ...ColorEntry) error {
	seq, err := generateOsc4Sequence(colors...)
	if err != nil {
		return err
	}
	os.Stdout.WriteString(seq) // Write the OSC 4 sequence to stdout
	return nil
}

// Generates the OSC 4 sequence for remapping colors
func generateOsc4Sequence(colors ...ColorEntry) (string, error) {

	// If no colors are provided, return an empty string (no sequence to emit)
	if len(colors) == 0 {
		return "", nil
	}

	// Sort the colors by their index to ensure the OSC 4 sequence is emitted in order
	sortedColors := make([]ColorEntry, len(colors))
	copy(sortedColors, colors) // Create a copy of the colors slice to avoid modifying the original
	sort.Slice(sortedColors, func(i, j int) bool {
		return sortedColors[i].Index < sortedColors[j].Index
	})

	// Use a strings.Builder for efficient string concatenation
	var seqBuilder strings.Builder
	seqBuilder.WriteString(oscStart) // Start the OSC 4 sequence

	for _, color := range sortedColors {
		// Validate the index is within the valid range (0-255)
		if color.Index < 0 || color.Index > 255 {
			return "", fmt.Errorf("invalid color index: %d", color.Index)
		}

		// Validate the color hex string is a valid 6-digit hex color (e.g., "#RRGGBB" or "RRGGBB")
		normalizedHex, err := validateAndNormalizeColorHex(color.Color)
		if err != nil {
			return "", err
		}

		// Generate the OSC 4 sequence to remap the color palette index to the given color
		seqBuilder.WriteString(fmt.Sprintf(";%d;%s", color.Index, normalizedHex))
	}

	seqBuilder.WriteString(oscEnd) // End the OSC 4 sequence

	return seqBuilder.String(), nil
}

// ----------------
// RESTORE: OSC 104
// ----------------

// Emit the OSC 104 sequence to reset the palette to default colors
func restorePalette(indices ...int) error {
	seq, err := generateOsc104Sequence(indices...)
	if err != nil {
		return err
	}
	os.Stdout.WriteString(seq) // Write the OSC 104 sequence to stdout
	return nil
}

// Generates the OSC 104 sequence to reset the palette to default colors
func generateOsc104Sequence(indices ...int) (string, error) {
	// Reset all colors if no specific indices are provided
	if len(indices) == 0 {
		return osc104 + oscEnd, nil
	}

	var seqBuilder strings.Builder
	seqBuilder.WriteString(osc104) // Start the OSC 104 sequence

	for _, index := range indices {
		// Validate the index is within the valid range (0-255)
		if index < 0 || index > 255 {
			return "", fmt.Errorf("invalid color index: %d", index)
		}
		seqBuilder.WriteString(fmt.Sprintf(";%d", index)) // Append the index to the sequence
	}

	seqBuilder.WriteString(oscEnd) // End the OSC 104 sequence

	return seqBuilder.String(), nil
}

// ----------------
// HELPER FUNCTIONS
// ----------------

// Validates that the given color hex string is a valid 6-digit hex color (e.g., "#RRGGBB" or "RRGGBB")
func validateAndNormalizeColorHex(colorHex string) (string, error) {
	colorHex = strings.TrimPrefix(colorHex, "#") // Remove leading '#' if present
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
