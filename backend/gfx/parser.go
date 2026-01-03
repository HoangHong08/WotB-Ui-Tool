package gfx

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// MetadataFormat represents the format of sprite metadata
type MetadataFormat int

const (
	FormatTXT  MetadataFormat = iota // .txt companion file format
	FormatEXTR                       // Embedded EXTR marker format
)

// ExtrMarker represents metadata embedded in YAML with EXTR marker
type ExtrMarker struct {
	Format     string   `json:"format"`     // "EXTR" identifier
	WebPFile   string   `json:"webpFile"`   // Path to WebP resource
	FrameCount int      `json:"frameCount"` // Total frames
	FrameList  []*Frame `json:"frameList"`  // Frame definitions
}

// ParserConfig holds configuration for metadata parsing
type ParserConfig struct {
	AllowMissingAtlas bool // If true, continue even if .txt not found
	DefaultFrameRate  int  // Default animation FPS (default: 12)
	MaxFramesPerAtlas int  // Safety limit (default: 10000)
}

// DefaultParserConfig returns parser with sensible defaults
func DefaultParserConfig() *ParserConfig {
	return &ParserConfig{
		AllowMissingAtlas: false,
		DefaultFrameRate:  12,
		MaxFramesPerAtlas: 10000,
	}
}

// Parser handles both TXT and EXTR format metadata
type Parser struct {
	config *ParserConfig
}

// NewParser creates a new metadata parser
func NewParser(config *ParserConfig) *Parser {
	if config == nil {
		config = DefaultParserConfig()
	}
	return &Parser{config: config}
}

// ParseMetadata detects and parses metadata in either format
func (p *Parser) ParseMetadata(source string) (*AtlasMetadata, MetadataFormat, error) {
	// Try TXT format first (most common)
	if metadata, err := ParseAtlas(source); err == nil {
		return metadata, FormatTXT, nil
	}

	// Try EXTR format (embedded in YAML)
	metadata, err := p.ParseEXTRMarker(source)
	if err == nil {
		return metadata, FormatEXTR, nil
	}

	return nil, FormatTXT, fmt.Errorf("unable to parse metadata: unsupported format")
}

// ParseEXTRMarker parses sprite metadata from EXTR marker in YAML
// Format example:
// # EXTR:START
// # webpFile: ~res:/ui/BrokenTanks.webp
// # frameCount: 4
// # frame0 270 7 45 32
// # frame1 225 7 45 32
// # EXTR:END
func (p *Parser) ParseEXTRMarker(yamlContent string) (*AtlasMetadata, error) {
	lines := strings.Split(yamlContent, "\n")

	extrStart := -1
	extrEnd := -1

	// Find EXTR markers
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "EXTR:START") {
			extrStart = i
		}
		if strings.Contains(trimmed, "EXTR:END") {
			extrEnd = i
			break
		}
	}

	if extrStart == -1 || extrEnd == -1 {
		return nil, fmt.Errorf("no EXTR marker found")
	}

	// Extract EXTR section
	extrLines := lines[extrStart : extrEnd+1]

	metadata := &AtlasMetadata{
		FrameList: make([]*Frame, 0),
	}

	var frameCount int

	for _, line := range extrLines {
		// Remove comment marker and trim
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			line = strings.TrimSpace(line[1:])
		}

		// Skip markers and empty lines
		if line == "" || strings.Contains(line, "EXTR:START") || strings.Contains(line, "EXTR:END") {
			continue
		}

		// Parse webpFile
		if strings.HasPrefix(line, "webpFile:") {
			metadata.WebPName = strings.TrimSpace(strings.TrimPrefix(line, "webpFile:"))
			continue
		}

		// Parse frameCount
		if strings.HasPrefix(line, "frameCount:") {
			countStr := strings.TrimSpace(strings.TrimPrefix(line, "frameCount:"))
			if count, err := strconv.Atoi(countStr); err == nil {
				frameCount = count
			}
			continue
		}

		// Parse frame definitions (frameName x y width height [data...])
		if parts := strings.Fields(line); len(parts) >= 5 {
			// Check if it looks like a frame definition
			if _, err := strconv.Atoi(parts[1]); err == nil {
				if frame, err := parseFrameLine(line); err == nil {
					// Safety check against excessive frames
					if len(metadata.FrameList) < p.config.MaxFramesPerAtlas {
						metadata.FrameList = append(metadata.FrameList, frame)
					}
				}
			}
		}
	}

	// Validate parsed data
	if metadata.WebPName == "" {
		return nil, fmt.Errorf("EXTR marker missing webpFile")
	}

	if len(metadata.FrameList) == 0 {
		return nil, fmt.Errorf("EXTR marker contains no frames")
	}

	if frameCount > 0 && len(metadata.FrameList) != frameCount {
		return nil, fmt.Errorf("frame count mismatch: expected %d, got %d", frameCount, len(metadata.FrameList))
	}

	return metadata, nil
}

// ExtractResources finds all ~res:/ asset references in YAML
func ExtractResources(yamlContent string) []string {
	// Regex pattern for ~res:/ paths
	pattern := regexp.MustCompile(`~res:/[^\s'"]+`)
	matches := pattern.FindAllString(yamlContent, -1)

	// Deduplicate
	seen := make(map[string]bool)
	var unique []string
	for _, match := range matches {
		if !seen[match] {
			seen[match] = true
			unique = append(unique, match)
		}
	}

	return unique
}

// ValidateSpriteSheet validates a sprite sheet has consistent frame data
func ValidateSpriteSheet(metadata *AtlasMetadata) error {
	if metadata == nil {
		return fmt.Errorf("metadata is nil")
	}

	if len(metadata.FrameList) == 0 {
		return fmt.Errorf("no frames in sprite sheet")
	}

	// Check for consistent dimensions (frames should have reasonable sizes)
	for i, frame := range metadata.FrameList {
		if frame.Width <= 0 || frame.Height <= 0 {
			return fmt.Errorf("frame %d (%s) has invalid dimensions: %dx%d", i, frame.Name, frame.Width, frame.Height)
		}

		// Sanity check: frames shouldn't be unreasonably large (> 4096x4096)
		if frame.Width > 4096 || frame.Height > 4096 {
			return fmt.Errorf("frame %d (%s) exceeds maximum dimension: %dx%d", i, frame.Name, frame.Width, frame.Height)
		}

		// X and Y should be non-negative
		if frame.X < 0 || frame.Y < 0 {
			return fmt.Errorf("frame %d (%s) has negative coordinates: %d,%d", i, frame.Name, frame.X, frame.Y)
		}
	}

	return nil
}

// DetectFormat attempts to determine metadata format from content
func DetectFormat(content string) MetadataFormat {
	// Check for EXTR markers
	if strings.Contains(content, "EXTR:START") && strings.Contains(content, "EXTR:END") {
		return FormatEXTR
	}

	// Default to TXT format
	return FormatTXT
}

// MergeMetadata combines metadata from multiple sources (useful for fallbacks)
func MergeMetadata(sources ...*AtlasMetadata) *AtlasMetadata {
	if len(sources) == 0 {
		return nil
	}

	merged := &AtlasMetadata{
		WebPName:  sources[0].WebPName,
		FileSize:  sources[0].FileSize,
		FrameList: make([]*Frame, 0),
	}

	// Use first non-empty WebPName
	for _, src := range sources {
		if src.WebPName != "" && merged.WebPName == "" {
			merged.WebPName = src.WebPName
		}
		if src.FileSize > 0 && merged.FileSize == 0 {
			merged.FileSize = src.FileSize
		}

		// Add unique frames (by name)
		seen := make(map[string]bool)
		for _, frame := range merged.FrameList {
			seen[frame.Name] = true
		}

		for _, frame := range src.FrameList {
			if !seen[frame.Name] {
				merged.FrameList = append(merged.FrameList, frame)
				seen[frame.Name] = true
			}
		}
	}

	return merged
}

// FormatString returns string representation of metadata format
func (mf MetadataFormat) String() string {
	switch mf {
	case FormatTXT:
		return "TXT"
	case FormatEXTR:
		return "EXTR"
	default:
		return "UNKNOWN"
	}
}
