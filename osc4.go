package main

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	oscStart = "\033]4"   // Start of the OSC 4 sequence
	oscEnd   = "\033\\"   // End of the OSC 4 sequence
	osc104   = "\033]104" // Start of the OSC 104 sequence
)

// Emits a OSC 4 sequence to remap the given color palette index (0-255) to the given color ("#RRGGBB")
//
// Reference: https://ghostty.org/docs/vt/osc/4
func setPaletteColor(index int, colorHex string) error {
	seq, err := generateOsc4Sequence(index, colorHex)
	if err != nil {
		return err
	}
	fmt.Printf("%s", seq) // Emit the OSC 4 sequence to remap the color
	return nil
}

// Generates the OSC 4 sequence for remapping a color palette index (0-255) to the given color ("#RRGGBB").
func generateOsc4Sequence(index int, colorHex string) (string, error) {
	// Validate the index is within the valid range (0-255)
	if index < 0 || index > 255 {
		return "", fmt.Errorf("invalid color index: %d", index)
	}

	// Validate the color hex string is a valid 6-digit hex color (e.g., "#RRGGBB" or "RRGGBB")
	normalizedHex, err := validateAndNormalizeColorHex(colorHex)
	if err != nil {
		return "", err
	}

	// Generate the OSC 4 sequence to remap the color palette index to the given color
	return fmt.Sprintf("%s;%d;%s%s", oscStart, index, normalizedHex, oscEnd), nil
}

// Emit the OSC 104 sequence to reset the palette to default colors
func resetPalette() {
	fmt.Printf("%s", generateOsc104Sequence())
}

// Generates the OSC 104 sequence to reset the palette to default colors
func generateOsc104Sequence() string {
	// TODO: oscReset will reset every color in the palette, even those we didn't change.
	// This should be fine for most use cases, but if we want to be more careful, we could track which colors we changed and only reset those
	// to avoid clobbering any other colors that may have been changed by the user or other programs. For now, we'll just reset everything.
	return fmt.Sprintf("%s%s", osc104, oscEnd)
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
