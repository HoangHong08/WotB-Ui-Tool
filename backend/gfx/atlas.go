package gfx

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Frame represents a single sprite frame in an atlas
type Frame struct {
	Name   string `json:"name"`   // Frame identifier (e.g., "frame0", "frame1")
	X      int    `json:"x"`      // X coordinate in sprite sheet
	Y      int    `json:"y"`      // Y coordinate in sprite sheet
	Width  int    `json:"width"`  // Frame width
	Height int    `json:"height"` // Frame height
	Data   string `json:"data"`   // Additional metadata (rotated, flipped, etc.)
}

// AtlasMetadata represents parsed sprite sheet metadata
type AtlasMetadata struct {
	WebPName  string   `json:"webpName"`  // Associated WebP filename
	FileSize  int64    `json:"fileSize"`  // WebP file size in bytes
	FrameList []*Frame `json:"frameList"` // All frames in the sprite sheet
}

// ParseAtlas parses a companion .txt atlas metadata file
// Expected format:
// Line 1: WebP filename
// Line 2: File size and header info
// Lines 3+: Frame definitions (frameName x y width height ...)
func ParseAtlas(filePath string) (*AtlasMetadata, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open atlas file: %w", err)
	}
	defer file.Close()

	atlas := &AtlasMetadata{
		FrameList: make([]*Frame, 0),
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++

		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines
		if line == "" {
			continue
		}

		switch lineNum {
		case 1:
			atlas.WebPName = line
		case 2:
			parts := strings.Fields(line)

			if len(parts) > 0 {
				if size, err := strconv.ParseInt(parts[0], 10, 64); err == nil {
					atlas.FileSize = size
				}
			}
		default:
			// Format: "frameName x y width height [additional data...]"
			if frame, err := parseFrameLine(line); err == nil {
				atlas.FrameList = append(atlas.FrameList, frame)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading atlas file: %w", err)
	}

	if atlas.WebPName == "" {
		return nil, fmt.Errorf("atlas missing WebP filename")
	}

	if len(atlas.FrameList) == 0 {
		return nil, fmt.Errorf("atlas contains no frames")
	}

	return atlas, nil
}

// parseFrameLine parses a single frame definition line
// Example: "frame0 270 7 45 32 0 2 0"
// Format: "frameName x y width height [data...]"
func parseFrameLine(line string) (*Frame, error) {
	parts := strings.Fields(line)

	if len(parts) < 5 {
		return nil, fmt.Errorf("invalid frame definition: %s", line)
	}

	x, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid x coordinate: %s", parts[1])
	}

	y, err := strconv.Atoi(parts[2])
	if err != nil {
		return nil, fmt.Errorf("invalid y coordinate: %s", parts[2])
	}

	width, err := strconv.Atoi(parts[3])
	if err != nil {
		return nil, fmt.Errorf("invalid width: %s", parts[3])
	}

	height, err := strconv.Atoi(parts[4])
	if err != nil {
		return nil, fmt.Errorf("invalid height: %s", parts[4])
	}

	data := ""
	if len(parts) > 5 {
		data = strings.Join(parts[5:], " ")
	}

	return &Frame{
		Name:   parts[0],
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
		Data:   data,
	}, nil
}

// FindAtlasFile finds the companion .txt atlas file for a WebP
// Looks for: filename.txt or filename.packed.txt in the same directory
func FindAtlasFile(webpPath string) (string, error) {
	dir := filepath.Dir(webpPath)
	base := filepath.Base(webpPath)
	baseName := strings.TrimSuffix(base, filepath.Ext(base))

	// Try exact name match first: image.txt
	atlasPath := filepath.Join(dir, baseName+".txt")
	if _, err := os.Stat(atlasPath); err == nil {
		return atlasPath, nil
	}

	// Try packed name: image.packed.txt
	packedPath := filepath.Join(dir, baseName+".packed.txt")
	if _, err := os.Stat(packedPath); err == nil {
		return packedPath, nil
	}

	return "", fmt.Errorf("no atlas file found for %s", base)
}

// GetAtlasForWebP is a convenience function that finds and parses the atlas for a WebP file
func GetAtlasForWebP(webpPath string) (*AtlasMetadata, error) {
	atlasPath, err := FindAtlasFile(webpPath)
	if err != nil {
		return nil, err
	}

	return ParseAtlas(atlasPath)
}

// GetFrame returns a frame by name (nil if not found)
func (a *AtlasMetadata) GetFrame(frameName string) *Frame {
	for _, frame := range a.FrameList {
		if frame.Name == frameName {
			return frame
		}
	}

	return nil
}

// GetFramesByPrefix returns all frames matching a prefix
// Useful for animation sequences (e.g., "frame" returns "frame0", "frame1", etc.)
func (a *AtlasMetadata) GetFramesByPrefix(prefix string) []*Frame {
	var matching []*Frame

	for _, frame := range a.FrameList {
		if strings.HasPrefix(frame.Name, prefix) {
			matching = append(matching, frame)
		}
	}

	return matching
}

// FrameIndex returns the index of a frame by name (-1 if not found)
func (a *AtlasMetadata) FrameIndex(frameName string) int {
	for i, frame := range a.FrameList {
		if frame.Name == frameName {
			return i
		}
	}

	return -1
}
