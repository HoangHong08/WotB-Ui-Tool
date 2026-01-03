package vfs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"wot-blitz-mod-studio/backend/dvpl"
	"wot-blitz-mod-studio/backend/gfx"
)

// Manager handles transparent read/write of regular and DVPL files
type Manager struct {
	rootPath string
	cache    map[string][]byte
}

// NewManager creates a new VFS manager
func NewManager(rootPath string) *Manager {
	return &Manager{
		rootPath: rootPath,
		cache:    make(map[string][]byte),
	}
}

// FileInfo represents file metadata
type FileInfo struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	IsDir    bool   `json:"isDir"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
	Type     string `json:"type"`
}

// ReadFile reads file content, transparently decrypting DVPL if needed
func (m *Manager) ReadFile(path string) ([]byte, error) {
	absPath := filepath.Join(m.rootPath, path)

	if cached, exists := m.cache[path]; exists {
		return cached, nil
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if isDVPL(data) {
		decrypted, err := dvpl.DecryptDVPL(data)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt DVPL: %w", err)
		}
		m.cache[path] = decrypted
		return decrypted, nil
	}

	m.cache[path] = data
	return data, nil
}

// WriteFile writes file content, encrypting if path ends in .dvpl
func (m *Manager) WriteFile(path string, content []byte) error {
	absPath := filepath.Join(m.rootPath, path)

	var toWrite []byte
	var err error

	if strings.HasSuffix(path, ".dvpl") || strings.HasSuffix(path, ".sc2") {
		toWrite, err = dvpl.EncryptDVPL(content)
		if err != nil {
			return fmt.Errorf("failed to encrypt DVPL: %w", err)
		}
	} else {
		toWrite = content
	}

	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(absPath, toWrite, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	m.cache[path] = content
	return nil
}

// ListDir lists directory contents recursively
func (m *Manager) ListDir(dirPath string) ([]FileInfo, error) {
	absPath := filepath.Join(m.rootPath, dirPath)

	var results []FileInfo

	err := filepath.WalkDir(absPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(m.rootPath, path)
		relPath = filepath.ToSlash(relPath)

		info, _ := d.Info()

		fileType := detectFileType(d.Name())

		results = append(results, FileInfo{
			Name:     d.Name(),
			Path:     relPath,
			IsDir:    d.IsDir(),
			Size:     info.Size(),
			Modified: info.ModTime().Unix(),
			Type:     fileType,
		})

		if d.IsDir() && strings.Count(path, string(filepath.Separator)) > 5 {
			return fs.SkipDir
		}

		return nil
	})

	return results, err
}

// isDVPL checks if data is DVPL encrypted (has DVPL footer)
func isDVPL(data []byte) bool {
	if len(data) < 20 {
		return false
	}
	return string(data[len(data)-4:]) == "DVPL"
}

// detectFileType returns file type based on extension
func detectFileType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".yaml", ".yml":
		return "yaml"
	case ".webp":
		return "webp"
	case ".dvpl", ".sc2":
		return "dvpl"
	case ".zip", ".tar", ".gz":
		return "archive"
	case ".tex":
		return "tex"
	case ".png", ".jpg", ".jpeg":
		return "image"
	default:
		return "file"
	}
}

// ReadWebPWithFrames reads a WebP file and its companion atlas metadata
// Returns the atlas structure with all frame definitions
func (m *Manager) ReadWebPWithFrames(webpPath string) (*gfx.WebPFrame, error) {
	absPath := filepath.Join(m.rootPath, webpPath)

	// Find the companion atlas file (relative to webpPath)
	atlasPath, err := gfx.FindAtlasFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("atlas file not found for WebP: %w", err)
	}

	// Read atlas content
	atlasContent, err := os.ReadFile(atlasPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read atlas file: %w", err)
	}

	// Parse atlas from content
	metadata, err := gfx.ParseAtlasFromContent(string(atlasContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse atlas: %w", err)
	}

	return &gfx.WebPFrame{
		WebPPath:  webpPath,
		AtlasPath: atlasPath,
		Metadata:  metadata,
	}, nil
}

// ClearCache clears the decryption cache
func (m *Manager) ClearCache() {
	m.cache = make(map[string][]byte)
}
