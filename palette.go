package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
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

// --------------
// PALETTE PARSER
// --------------

// PaletteParser defines the interface for parsing palette files of different formats (e.g., JSON, YAML, etc.)
type PaletteParser interface {
	// Parse reads a palette file from the given io.Reader and returns a map of color indices to their corresponding hex colors
	Parse(r io.Reader) (map[int]string, error)
	// Extensions returns the file extensions that the parser can handle (e.g., ".json", ".yaml")
	Extensions() []string
}

// JSONParser implements the PaletteParser interface for parsing JSON palette files
type JSONParser struct{}

// Extensions returns the file extensions that the JSONParser can handle (in this case, ".json")
func (JSONParser) Extensions() []string {
	return []string{".json"}
}

// Parse reads a JSON palette file and returns a map of color indices to their corresponding hex colors
func (JSONParser) Parse(r io.Reader) (map[int]string, error) {
	var raw map[string]string
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// A map to hold the resolved color indices and their corresponding hex colors
	colors := make(map[int]string, len(raw))
	for key, hex := range raw {

		// Resolve the color key (either a named color or a numeric index) to its corresponding palette index (0-255)
		index, err := resolveIndex(key)
		if err != nil {
			return nil, fmt.Errorf("invalid color index %q: %w", key, err)
		}

		// Validate and normalize the color hex string before storing it in the map
		normalized, err := validateAndNormalizeColorHex(hex)
		if err != nil {
			return nil, fmt.Errorf("invalid color hex %q for index %d: %w", hex, index, err)
		}

		colors[index] = normalized // Store the normalized hex color in the map with the resolved index
	}

	return colors, nil
}

// List of supported palette parsers
var parsers = []PaletteParser{
	JSONParser{},
}

// ParserForExtension returns the appropriate PaletteParser for the given file extension
func ParserForExtension(filepath string) (PaletteParser, error) {
	for _, parser := range parsers {
		if slices.Contains(parser.Extensions(), path.Ext(filepath)) {
			return parser, nil
		}
	}
	return nil, fmt.Errorf("unsupported palette format: %s", filepath)
}

// Parse a palette file and return a slice of ColorEntry structs representing the colors in the palette
func parsePaletteFile(filepath string) ([]ColorEntry, error) {

	// Determine the appropriate parser for the given file extension
	parser, err := ParserForExtension(filepath)
	if err != nil {
		return nil, err
	}

	// Open the palette file for reading
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open palette file %q: %w", filepath, err)
	}
	defer file.Close()

	// Parse the palette file using the selected parser
	raw, err := parser.Parse(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse palette file %q: %w", filepath, err)
	}

	// Convert the parsed map of color indices to a slice of ColorEntry structs for further processing
	colors := make([]ColorEntry, 0, len(raw))
	for idx, hex := range raw {
		colors = append(colors, ColorEntry{Index: idx, Color: hex})
	}

	// Sort the colors by their index to ensure consistent ordering
	sort.Slice(colors, func(i, j int) bool {
		return colors[i].Index < colors[j].Index
	})
	return colors, nil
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
