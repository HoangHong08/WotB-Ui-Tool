package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"wot-blitz-mod-studio/backend/dvpl"
	"wot-blitz-mod-studio/backend/gfx"
	"wot-blitz-mod-studio/backend/vfs"
	"wot-blitz-mod-studio/backend/yaml"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx          context.Context
	parser       *yaml.Parser
	vfsManager   *vfs.Manager
	gameDataPath string
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		parser: yaml.NewParser(),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Try to detect game data path from common locations
	a.detectGameDataPath()
}

// detectGameDataPath tries to find the game data directory
func (a *App) detectGameDataPath() {
	// Common paths to check
	paths := []string{
		"/opt/wot-blitz",
		"/opt/games/wot-blitz",
		"/home/wot-blitz",
		"/usr/local/games/wot-blitz",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			a.gameDataPath = path
			return
		}
	}
}

// SetGameDataPath sets the path to game data directory
func (a *App) SetGameDataPath(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	a.gameDataPath = path
	a.vfsManager = vfs.NewManager(path)
	return nil
}

// OpenFile opens and parses a UI file (DVPL or YAML)
func (a *App) OpenFile(filePath string) (*yaml.FileData, error) {
	if filePath == "" {
		return nil, fmt.Errorf("file path is empty")
	}

	// Read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Detect format and decrypt if needed
	var yamlContent []byte
	if dvpl.IsDVPL(data) {
		// Decrypt DVPL
		decrypted, err := dvpl.DecryptDVPL(data)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt DVPL: %w", err)
		}
		yamlContent = decrypted
	} else {
		// Assume YAML
		yamlContent = data
	}

	// Parse YAML
	pkg, err := a.parser.Parse(yamlContent)
	if err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Extract assets
	assets := a.parser.ExtractAssets(pkg)

	return &yaml.FileData{
		Path:    filePath,
		Content: string(yamlContent),
		Package: pkg,
		Assets:  assets,
	}, nil
}

// SaveFile saves the modified content back to file
func (a *App) SaveFile(filePath string, content string, wasDVPL bool) error {
	if filePath == "" {
		return fmt.Errorf("file path is empty")
	}

	contentBytes := []byte(content)

	// If original was DVPL, encrypt before saving
	if wasDVPL {
		encrypted, err := dvpl.EncryptDVPL(contentBytes)
		if err != nil {
			return fmt.Errorf("failed to encrypt DVPL: %w", err)
		}
		contentBytes = encrypted
	}

	// Write file
	if err := os.WriteFile(filePath, contentBytes, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// ParseYAML parses YAML content and returns the structured data
func (a *App) ParseYAML(content string) (*yaml.UIPackage, error) {
	if content == "" {
		return nil, fmt.Errorf("content is empty")
	}

	pkg, err := a.parser.Parse([]byte(content))
	if err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	return pkg, nil
}

// GenerateYAML generates YAML content from parsed data
func (a *App) GenerateYAML(pkg *yaml.UIPackage) (string, error) {
	if pkg == nil {
		return "", fmt.Errorf("package is nil")
	}

	content, err := a.parser.Generate(pkg)
	if err != nil {
		return "", fmt.Errorf("generate failed: %w", err)
	}

	return string(content), nil
}

// FindControl finds a control by name in the current package
func (a *App) FindControl(pkg *yaml.UIPackage, name string) *yaml.UIControl {
	return a.parser.FindControlByName(pkg, name)
}

// SelectFile opens a file picker dialog
func (a *App) SelectFile() (string, error) {
	options := runtime.OpenDialogOptions{
		DefaultDirectory: a.gameDataPath,
		Title:            "Select YAML or DVPL file",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "UI Files (*.yaml, *.sc2, *.dvpl)",
				Pattern:     "*.yaml;*.sc2;*.dvpl",
			},
			{
				DisplayName: "YAML files (*.yaml)",
				Pattern:     "*.yaml",
			},
			{
				DisplayName: "DVPL files (*.sc2, *.dvpl)",
				Pattern:     "*.sc2;*.dvpl",
			},
			{
				DisplayName: "All files (*.*)",
				Pattern:     "*.*",
			},
		},
	}

	filePath, err := runtime.OpenFileDialog(a.ctx, options)
	if err != nil {
		return "", err
	}

	return filePath, nil
}

// SelectFolder opens a folder picker dialog
func (a *App) SelectFolder() (string, error) {
	options := runtime.OpenDialogOptions{
		DefaultDirectory: a.gameDataPath,
		Title:            "Select WoT Blitz Game Data Folder",
	}

	folderPath, err := runtime.OpenFileDialog(a.ctx, options)
	if err != nil {
		return "", err
	}

	a.gameDataPath = folderPath
	a.vfsManager = vfs.NewManager(folderPath)
	return folderPath, nil
}

// VFSListDir lists directory contents using VFS
func (a *App) VFSListDir(dirPath string) ([]vfs.FileInfo, error) {
	if a.vfsManager == nil {
		return nil, fmt.Errorf("VFS not initialized, set game data path first")
	}
	return a.vfsManager.ListDir(dirPath)
}

// VFSReadFile reads file content via VFS (transparent DVPL decryption)
func (a *App) VFSReadFile(filePath string) (string, error) {
	if a.vfsManager == nil {
		return "", fmt.Errorf("VFS not initialized, set game data path first")
	}

	content, err := a.vfsManager.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// VFSWriteFile writes file content via VFS (transparent DVPL encryption)
func (a *App) VFSWriteFile(filePath string, content string) error {
	if a.vfsManager == nil {
		return fmt.Errorf("VFS not initialized, set game data path first")
	}

	return a.vfsManager.WriteFile(filePath, []byte(content))
}

// ================== GFX Inspector Methods ==================

// ReadWebPWithFrames reads a WebP sprite sheet and its companion atlas metadata
// Returns the atlas structure with all frame definitions
// filePath: path to the .webp file
func (a *App) ReadWebPWithFrames(filePath string) (*gfx.WebPFrame, error) {
	if a.vfsManager == nil {
		return nil, fmt.Errorf("VFS not initialized, set game data path first")
	}

	webpFrame, err := a.vfsManager.ReadWebPWithFrames(filePath)
	if err != nil {
		return nil, err
	}

	// Read the WebP binary data and encode as base64 for transmission
	webpData, err := a.vfsManager.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read WebP file: %w", err)
	}

	webpFrame.WebPBase64 = base64.StdEncoding.EncodeToString([]byte(webpData))

	return webpFrame, nil
}

// GetAtlasMetadata parses just the atlas metadata without reading the WebP
// Useful for quickly getting frame information
func (a *App) GetAtlasMetadata(webpPath string) (*gfx.AtlasMetadata, error) {
	if a.vfsManager == nil {
		return nil, fmt.Errorf("VFS not initialized, set game data path first")
	}

	// Find the companion atlas file
	atlasPath, err := gfx.FindAtlasFile(webpPath)
	if err != nil {
		return nil, err
	}

	// Read atlas content via VFS
	atlasContent, err := a.vfsManager.ReadFile(atlasPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read atlas: %w", err)
	}

	// Parse the atlas
	metadata, err := gfx.ParseAtlasFromContent(string(atlasContent))
	if err != nil {
		return nil, err
	}

	return metadata, nil
}

// GetFrameHighlight returns the highlight region for a specific frame
// webpPath: path to the WebP file
// frameName: name of the frame (e.g., "frame0", "frame1")
func (a *App) GetFrameHighlight(webpPath string, frameName string) (*gfx.FrameHighlight, error) {
	if a.vfsManager == nil {
		return nil, fmt.Errorf("VFS not initialized, set game data path first")
	}

	webpFrame, err := a.vfsManager.ReadWebPWithFrames(webpPath)
	if err != nil {
		return nil, err
	}

	highlight := webpFrame.ExtractFrame(frameName)
	if highlight == nil {
		return nil, fmt.Errorf("frame not found: %s", frameName)
	}

	return highlight, nil
}

// GetAnimationSequence returns all frames matching a prefix pattern for animation
// webpPath: path to the WebP file
// prefix: frame name prefix (e.g., "frame" returns "frame0", "frame1", etc.)
func (a *App) GetAnimationSequence(webpPath string, prefix string) (*gfx.AnimationSequence, error) {
	if a.vfsManager == nil {
		return nil, fmt.Errorf("VFS not initialized, set game data path first")
	}

	webpFrame, err := a.vfsManager.ReadWebPWithFrames(webpPath)
	if err != nil {
		return nil, err
	}

	sequence := webpFrame.GetAnimationFrames(prefix)
	if sequence == nil {
		return nil, fmt.Errorf("no frames found with prefix: %s", prefix)
	}

	return sequence, nil
}

// ================== Validation Methods ==================

// ValidationErrorResponse represents a single validation error for frontend
type ValidationErrorResponse struct {
	Severity string                 `json:"severity"` // "error", "warning", "info"
	Code     string                 `json:"code"`
	Message  string                 `json:"message"`
	Location string                 `json:"location"`
	Details  map[string]interface{} `json:"details"`
}

// ValidationResultResponse is the complete validation result for frontend
type ValidationResultResponse struct {
	Valid    bool                       `json:"valid"`
	Errors   []*ValidationErrorResponse `json:"errors"`
	Warnings []*ValidationErrorResponse `json:"warnings"`
	Info     []*ValidationErrorResponse `json:"info"`
}

// ValidateYAML validates YAML syntax and structure
// Returns validation result with all errors, warnings, and info messages
func (a *App) ValidateYAML(filePath string) *ValidationResultResponse {
	if a.vfsManager == nil {
		return &ValidationResultResponse{
			Valid: false,
			Errors: []*ValidationErrorResponse{
				{
					Severity: "error",
					Code:     "VFS_NOT_INIT",
					Message:  "VFS not initialized, set game data path first",
				},
			},
		}
	}

	validator := vfs.NewValidator(a.vfsManager)
	result := validator.ValidateYAML(filePath)

	return convertValidationResult(result)
}

// ValidateAssets checks if all ~res:/ references in a file exist
// Returns validation result with missing asset reports
func (a *App) ValidateAssets(filePath string) *ValidationResultResponse {
	if a.vfsManager == nil {
		return &ValidationResultResponse{
			Valid: false,
			Errors: []*ValidationErrorResponse{
				{
					Severity: "error",
					Code:     "VFS_NOT_INIT",
					Message:  "VFS not initialized, set game data path first",
				},
			},
		}
	}

	validator := vfs.NewValidator(a.vfsManager)
	result := validator.ValidateAssets(filePath)

	return convertValidationResult(result)
}

// ValidateDVPL checks DVPL file integrity and compression validity
// Returns validation result with DVPL-specific checks
func (a *App) ValidateDVPL(filePath string) *ValidationResultResponse {
	if a.vfsManager == nil {
		return &ValidationResultResponse{
			Valid: false,
			Errors: []*ValidationErrorResponse{
				{
					Severity: "error",
					Code:     "VFS_NOT_INIT",
					Message:  "VFS not initialized, set game data path first",
				},
			},
		}
	}

	validator := vfs.NewValidator(a.vfsManager)
	result := validator.ValidateDVPL(filePath)

	return convertValidationResult(result)
}

// ValidateComprehensive runs all validation checks on a file
// Combines YAML, asset, and DVPL validation
func (a *App) ValidateComprehensive(filePath string) *ValidationResultResponse {
	if a.vfsManager == nil {
		return &ValidationResultResponse{
			Valid: false,
			Errors: []*ValidationErrorResponse{
				{
					Severity: "error",
					Code:     "VFS_NOT_INIT",
					Message:  "VFS not initialized, set game data path first",
				},
			},
		}
	}

	validator := vfs.NewValidator(a.vfsManager)
	result := validator.ValidateComprehensive(filePath)

	return convertValidationResult(result)
}

// Helper function to convert internal validation result to response format
func convertValidationResult(result *vfs.ValidationResult) *ValidationResultResponse {
	resp := &ValidationResultResponse{
		Valid:    result.Valid,
		Errors:   make([]*ValidationErrorResponse, 0),
		Warnings: make([]*ValidationErrorResponse, 0),
		Info:     make([]*ValidationErrorResponse, 0),
	}

	for _, err := range result.Errors {
		resp.Errors = append(resp.Errors, &ValidationErrorResponse{
			Severity: err.Severity,
			Code:     err.Code,
			Message:  err.Message,
			Location: err.Location,
			Details:  err.Details,
		})
	}

	for _, warn := range result.Warnings {
		resp.Warnings = append(resp.Warnings, &ValidationErrorResponse{
			Severity: warn.Severity,
			Code:     warn.Code,
			Message:  warn.Message,
			Location: warn.Location,
			Details:  warn.Details,
		})
	}

	for _, info := range result.Info {
		resp.Info = append(resp.Info, &ValidationErrorResponse{
			Severity: info.Severity,
			Code:     info.Code,
			Message:  info.Message,
			Location: info.Location,
			Details:  info.Details,
		})
	}

	return resp
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
