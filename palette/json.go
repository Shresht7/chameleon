package palette

import (
	"encoding/json"
	"fmt"
	"io"
)

// -----------
// JSON PARSER
// -----------

// JSONParser implements the PaletteParser interface for parsing JSON palette files
type JSONParser struct{}

// Extensions returns the file extensions that the JSONParser can handle (in this case, ".json")
func (JSONParser) Extensions() []string {
	return []string{".json"}
}

// Parse reads a JSON palette file and returns the color palette
func (JSONParser) Parse(r io.Reader) ([]ColorEntry, error) {
	var raw map[string]string
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Build the color entries from the resolved key-value pairs
	colors := make([]ColorEntry, 0, len(raw))
	for key, hex := range raw {

		// Resolve the color key (either a named color or a numeric index) to its corresponding palette index (0-255)
		index, err := resolveIndex(key)
		if err != nil {
			return nil, fmt.Errorf("invalid color index %q: %w", key, err)
		}

		// Validate and normalize the color hex string
		normalized, err := validateAndNormalizeColorHex(hex)
		if err != nil {
			return nil, fmt.Errorf("invalid color hex %q for index %d: %w", hex, index, err)
		}

		colors = append(colors, ColorEntry{Index: index, Color: normalized})
	}

	return colors, nil
}
