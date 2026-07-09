package palette

import (
	"fmt"
	"os"
	"strings"
)

const (
	ESC      = "\033"      // Escape character
	OSC      = ESC + "]"   // OSC sequence prefix
	OSC4     = OSC + "4"   // OSC 4 sequence prefix
	OSC104   = OSC + "104" // OSC 104 sequence prefix
	OSC_TERM = ESC + "\\"  // String Terminator
)

// ----------
// SET: OSC 4
// ----------

// Emits a OSC 4 sequence to remap the given colors
//
// Reference: https://ghostty.org/docs/vt/osc/4
func SetPaletteColor(colors ...ColorEntry) error {
	seq, err := generateOsc4Sequence(colors...)
	if err != nil {
		return err
	}
	os.Stdout.WriteString(seq)
	return nil
}

// Generates the OSC 4 sequence for remapping colors
func generateOsc4Sequence(colors ...ColorEntry) (string, error) {

	// If no colors are provided, return an empty string (no sequence to emit)
	if len(colors) == 0 {
		return "", nil
	}

	// Use a strings.Builder for efficient string concatenation
	var seqBuilder strings.Builder
	seqBuilder.WriteString(OSC4) // Start the OSC 4 sequence

	for _, color := range colors {
		// Validate the color index is within the valid range (0-255)
		if color.Index < 0 || color.Index > 255 {
			return "", fmt.Errorf("invalid color index: %d", color.Index)
		}

		// Validate the color hex string is a valid 6-digit hex color (e.g., "#RRGGBB" or "RRGGBB")
		normalizedHex, err := validateAndNormalizeColorHex(color.Color)
		if err != nil {
			return "", err
		}

		// Generate the OSC 4 sequence to remap the color palette index to the given color
		fmt.Fprintf(&seqBuilder, ";%d;%s", color.Index, normalizedHex)
	}

	seqBuilder.WriteString(OSC_TERM) // OSC Terminator (ST) to end the sequence

	return seqBuilder.String(), nil
}

// ----------------
// RESTORE: OSC 104
// ----------------

// Emit the OSC 104 sequence to reset the palette to default colors
func RestorePalette(indices ...int) error {
	seq, err := generateOsc104Sequence(indices...)
	if err != nil {
		return err
	}
	os.Stdout.WriteString(seq)
	return nil
}

// Generates the OSC 104 sequence to reset the palette to default colors
func generateOsc104Sequence(indices ...int) (string, error) {
	// Reset all colors if no specific indices are provided
	if len(indices) == 0 {
		return OSC104 + OSC_TERM, nil
	}

	var seqBuilder strings.Builder
	seqBuilder.WriteString(OSC104) // Start the OSC 104 sequence

	for _, index := range indices {
		// Validate the index is within the valid range (0-255)
		if index < 0 || index > 255 {
			return "", fmt.Errorf("invalid color index: %d", index)
		}
		fmt.Fprintf(&seqBuilder, ";%d", index) // Append the index to the sequence
	}

	seqBuilder.WriteString(OSC_TERM) // OSC Terminator (ST) to end the sequence

	return seqBuilder.String(), nil
}
