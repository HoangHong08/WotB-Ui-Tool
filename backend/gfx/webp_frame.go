package gfx

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

// WebPFrame represents a WebP image with associated sprite frame metadata
type WebPFrame struct {
	WebPPath   string         `json:"webpPath"`
	AtlasPath  string         `json:"atlasPath"`
	Metadata   *AtlasMetadata `json:"metadata"`
	WebPBase64 string         `json:"webpBase64"` // Base64-encoded image data
}

// FrameHighlight represents the position and size of a frame for overlay highlighting
type FrameHighlight struct {
	FrameName string `json:"frameName"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

// AnimationSequence represents a sequence of frames for animation
type AnimationSequence struct {
	Name       string   `json:"name"`
	FrameNames []string `json:"frameNames"`
	FrameRate  int      `json:"frameRate"`
}

// ReadWebPWithFrames reads a WebP file and its associated atlas metadata
func ReadWebPWithFrames(webpPath string) (*WebPFrame, error) {
	// Find the atlas file
	atlasPath, err := FindAtlasFile(webpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to find atlas: %w", err)
	}

	// Parse the atlas file
	metadata, err := ParseAtlas(atlasPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse atlas: %w", err)
	}

	// Read the WebP file
	webpData, err := os.ReadFile(webpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read WebP file: %w", err)
	}

	// Encode to base64
	webpBase64 := base64.StdEncoding.EncodeToString(webpData)

	return &WebPFrame{
		WebPPath:   webpPath,
		AtlasPath:  atlasPath,
		Metadata:   metadata,
		WebPBase64: webpBase64,
	}, nil
}

// ExtractFrame returns the highlight region for a specific frame
func (wf *WebPFrame) ExtractFrame(frameName string) *FrameHighlight {
	if wf.Metadata == nil {
		return nil
	}

	frame := wf.Metadata.GetFrame(frameName)
	if frame == nil {
		return nil
	}

	return &FrameHighlight{
		FrameName: frame.Name,
		X:         frame.X,
		Y:         frame.Y,
		Width:     frame.Width,
		Height:    frame.Height,
	}
}

// GetAnimationFrames extracts a sequence of frames matching a prefix
func (wf *WebPFrame) GetAnimationFrames(prefix string) *AnimationSequence {
	if wf.Metadata == nil {
		return nil
	}

	frames := wf.Metadata.GetFramesByPrefix(prefix)
	if len(frames) == 0 {
		return nil
	}

	frameNames := make([]string, len(frames))
	for i, f := range frames {
		frameNames[i] = f.Name
	}

	return &AnimationSequence{
		Name:       prefix,
		FrameNames: frameNames,
		FrameRate:  12, // Default frame rate
	}
}

// ParseAtlasFromContent parses atlas metadata from string content
func ParseAtlasFromContent(content string) (*AtlasMetadata, error) {
	lines := splitLines(content)
	atlas := &AtlasMetadata{
		FrameList: make([]*Frame, 0),
	}

	for lineNum, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		switch lineNum + 1 {
		case 1:
			atlas.WebPName = line
		case 2:
			parts := strings.Fields(line)
			if len(parts) > 0 {
				if size, err := parseIntSafe(parts[0]); err == nil {
					atlas.FileSize = int64(size)
				}
			}
		default:
			if frame, err := parseFrameLine(line); err == nil {
				atlas.FrameList = append(atlas.FrameList, frame)
			}
		}
	}

	if atlas.WebPName == "" {
		return nil, fmt.Errorf("atlas missing WebP filename")
	}

	if len(atlas.FrameList) == 0 {
		return nil, fmt.Errorf("atlas contains no frames")
	}

	return atlas, nil
}

// Helper functions

func splitLines(content string) []string {
	// Handle different line endings
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	return strings.Split(content, "\n")
}

func parseIntSafe(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// ValidateWebP checks if a file is a valid WebP and has atlas metadata
func ValidateWebP(webpPath string) error {
	// Check file exists
	if _, err := os.Stat(webpPath); err != nil {
		return fmt.Errorf("WebP file not found: %w", err)
	}

	// Check for atlas file
	atlasPath, err := FindAtlasFile(webpPath)
	if err != nil {
		return fmt.Errorf("atlas file not found: %w", err)
	}

	// Try to parse atlas
	if _, err := ParseAtlas(atlasPath); err != nil {
		return fmt.Errorf("invalid atlas file: %w", err)
	}

	return nil
}

// ExtractFrameRegion extracts a specific frame from the WebP as a separate image
// This would require image processing capabilities (e.g., image/draw package)
func (wf *WebPFrame) ExtractFrameRegion(frameName string) ([]byte, error) {
	frame := wf.Metadata.GetFrame(frameName)
	if frame == nil {
		return nil, fmt.Errorf("frame not found: %s", frameName)
	}

	// Note: Actual frame extraction would require:
	// 1. Decode WebP to image.Image
	// 2. Create new image with frame dimensions
	// 3. Copy pixels from source region
	// 4. Encode back to PNG/WebP
	// This is a placeholder for the actual implementation
	return nil, fmt.Errorf("frame extraction not yet implemented")
}
