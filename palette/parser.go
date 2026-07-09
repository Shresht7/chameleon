package palette

import (
	"fmt"
	"io"
	"os"
	"path"
	"slices"
)

// --------------
// PALETTE PARSER
// --------------

// PaletteParser defines the interface for parsing palette files of different formats (e.g., JSON, YAML, etc.)
type PaletteParser interface {
	// Parse reads a palette file from the given io.Reader and returns the color palette entries in document order
	Parse(r io.Reader) ([]ColorEntry, error)
	// Extensions returns the file extensions that the parser can handle (e.g., ".json", ".yaml")
	Extensions() []string
}

// -------
// PARSERS
// -------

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

// ParsePaletteFile reads a palette file and returns a slice of ColorEntry structs representing the colors in the palette
func ParsePaletteFile(filepath string) ([]ColorEntry, error) {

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
	colors, err := parser.Parse(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse palette file %q: %w", filepath, err)
	}

	return colors, nil
}
