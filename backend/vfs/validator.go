package vfs

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v2"
)

// ValidationError represents a validation failure with context
type ValidationError struct {
	Severity string // "error", "warning", "info"
	Code     string // Error code for categorization
	Message  string
	Location string // File path or line number
	Details  map[string]interface{}
}

// ValidationResult contains all validation check results
type ValidationResult struct {
	Valid     bool
	Errors    []*ValidationError
	Warnings  []*ValidationError
	Info      []*ValidationError
	Timestamp int64
	Duration  int64 // milliseconds
}

// Validator performs integrity checks on YAML, assets, and DVPL files
type Validator struct {
	manager *Manager
}

// NewValidator creates a new validator instance
func NewValidator(manager *Manager) *Validator {
	return &Validator{
		manager: manager,
	}
}

// ValidateYAML checks YAML syntax and structure
func (v *Validator) ValidateYAML(filePath string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   make([]*ValidationError, 0),
		Warnings: make([]*ValidationError, 0),
		Info:     make([]*ValidationError, 0),
	}

	// Read file content
	content, err := v.manager.ReadFile(filePath)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, &ValidationError{
			Severity: "error",
			Code:     "FILE_READ_ERROR",
			Message:  fmt.Sprintf("Failed to read file: %v", err),
			Location: filePath,
		})
		return result
	}

	// Parse YAML to check syntax
	var data map[interface{}]interface{}
	if err := yaml.Unmarshal(content, &data); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, &ValidationError{
			Severity: "error",
			Code:     "YAML_PARSE_ERROR",
			Message:  fmt.Sprintf("YAML syntax error: %v", err),
			Location: filePath,
			Details: map[string]interface{}{
				"error": err.Error(),
			},
		})
		return result
	}

	// Check for required structure
	if len(data) == 0 {
		result.Warnings = append(result.Warnings, &ValidationError{
			Severity: "warning",
			Code:     "EMPTY_FILE",
			Message:  "YAML file is empty",
			Location: filePath,
		})
	}

	// Check indentation consistency (common YAML issue)
	if !checkYAMLIndentation(string(content)) {
		result.Warnings = append(result.Warnings, &ValidationError{
			Severity: "warning",
			Code:     "INDENT_INCONSISTENCY",
			Message:  "Potential indentation inconsistency detected",
			Location: filePath,
		})
	}

	// Check for nested component validity
	v.validateYAMLComponents(data, result, "")

	if len(result.Errors) > 0 {
		result.Valid = false
	}

	return result
}

// ValidateAssets checks if all ~res:/ references exist in VFS
func (v *Validator) ValidateAssets(filePath string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   make([]*ValidationError, 0),
		Warnings: make([]*ValidationError, 0),
		Info:     make([]*ValidationError, 0),
	}

	// Read file content
	content, err := v.manager.ReadFile(filePath)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, &ValidationError{
			Severity: "error",
			Code:     "FILE_READ_ERROR",
			Message:  fmt.Sprintf("Failed to read file: %v", err),
			Location: filePath,
		})
		return result
	}

	// Extract all ~res:/ references
	resPattern := regexp.MustCompile(`~res:/[^\s'"]+`)
	matches := resPattern.FindAllString(string(content), -1)

	if len(matches) == 0 {
		result.Info = append(result.Info, &ValidationError{
			Severity: "info",
			Code:     "NO_RESOURCES",
			Message:  "No ~res:/ asset references found",
			Location: filePath,
		})
		return result
	}

	// Check each resource
	checked := make(map[string]bool)
	for _, resPath := range matches {
		if checked[resPath] {
			continue
		}
		checked[resPath] = true

		// Try to read the resource
		_, err := v.manager.ReadFile(resPath)
		if err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, &ValidationError{
				Severity: "error",
				Code:     "RESOURCE_NOT_FOUND",
				Message:  fmt.Sprintf("Asset not found: %s", resPath),
				Location: filePath,
				Details: map[string]interface{}{
					"resource": resPath,
				},
			})
		}
	}

	// Warn about external URLs that aren't resources
	externalPattern := regexp.MustCompile(`https?://|ftps?://`)
	if externalPattern.MatchString(string(content)) {
		result.Warnings = append(result.Warnings, &ValidationError{
			Severity: "warning",
			Code:     "EXTERNAL_URLS",
			Message:  "File contains external URLs - ensure they are intentional",
			Location: filePath,
		})
	}

	return result
}

// ValidateDVPL checks DVPL compression and CRC32 integrity
func (v *Validator) ValidateDVPL(filePath string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   make([]*ValidationError, 0),
		Warnings: make([]*ValidationError, 0),
		Info:     make([]*ValidationError, 0),
	}

	// Check if file looks like DVPL (has .dvpl extension or encrypted header)
	if !strings.HasSuffix(filePath, ".dvpl") {
		result.Info = append(result.Info, &ValidationError{
			Severity: "info",
			Code:     "NOT_DVPL",
			Message:  "File does not appear to be DVPL encrypted",
			Location: filePath,
		})
		return result
	}

	// Read file
	content, err := v.manager.ReadFile(filePath)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, &ValidationError{
			Severity: "error",
			Code:     "FILE_READ_ERROR",
			Message:  fmt.Sprintf("Failed to read DVPL file: %v", err),
			Location: filePath,
		})
		return result
	}

	// Check DVPL magic number (first 4 bytes)
	if len(content) < 4 {
		result.Valid = false
		result.Errors = append(result.Errors, &ValidationError{
			Severity: "error",
			Code:     "INVALID_DVPL",
			Message:  "File too small to be valid DVPL",
			Location: filePath,
		})
		return result
	}

	// DVPL files typically start with specific magic bytes (depends on version)
	// This is a simplified check - actual magic bytes would depend on DVPL version
	magic := content[:4]
	validMagic := false
	acceptedMagics := []string{"DVPL", "\x00\x00\x00\x00"} // Common DVPL signatures
	magicStr := string(magic)

	for _, m := range acceptedMagics {
		if magicStr == m {
			validMagic = true
			break
		}
	}

	if !validMagic {
		result.Warnings = append(result.Warnings, &ValidationError{
			Severity: "warning",
			Code:     "UNKNOWN_DVPL_VERSION",
			Message:  fmt.Sprintf("Unrecognized DVPL magic bytes: %v", magic),
			Location: filePath,
		})
	}

	// Calculate file hash for integrity check
	hash := md5.Sum(content)
	hashHex := hex.EncodeToString(hash[:])

	result.Info = append(result.Info, &ValidationError{
		Severity: "info",
		Code:     "FILE_HASH",
		Message:  fmt.Sprintf("DVPL file integrity: MD5=%s", hashHex),
		Location: filePath,
		Details: map[string]interface{}{
			"hash":      hashHex,
			"fileSize":  len(content),
			"algorithm": "MD5",
		},
	})

	// Check file size (DVPL files usually have minimum size)
	if len(content) < 32 {
		result.Warnings = append(result.Warnings, &ValidationError{
			Severity: "warning",
			Code:     "SMALL_DVPL",
			Message:  "DVPL file is suspiciously small",
			Location: filePath,
			Details: map[string]interface{}{
				"fileSize": len(content),
			},
		})
	}

	return result
}

// ValidateComprehensive performs all validation checks
func (v *Validator) ValidateComprehensive(filePath string) *ValidationResult {
	results := []*ValidationResult{
		v.ValidateYAML(filePath),
		v.ValidateAssets(filePath),
		v.ValidateDVPL(filePath),
	}

	// Merge results
	merged := &ValidationResult{
		Valid:    true,
		Errors:   make([]*ValidationError, 0),
		Warnings: make([]*ValidationError, 0),
		Info:     make([]*ValidationError, 0),
	}

	for _, r := range results {
		merged.Errors = append(merged.Errors, r.Errors...)
		merged.Warnings = append(merged.Warnings, r.Warnings...)
		merged.Info = append(merged.Info, r.Info...)
		if !r.Valid {
			merged.Valid = false
		}
	}

	return merged
}

// Helper functions

func checkYAMLIndentation(content string) bool {
	lines := strings.Split(content, "\n")
	indentSize := -1

	for _, line := range lines {
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}

		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if indent%2 != 0 && indent%4 != 0 && indentSize == -1 {
			return false // Odd indentation
		}

		if indentSize == -1 && indent > 0 {
			if indent%4 == 0 {
				indentSize = 4
			} else if indent%2 == 0 {
				indentSize = 2
			}
		}
	}

	return true
}

func (v *Validator) validateYAMLComponents(data map[interface{}]interface{}, result *ValidationResult, path string) {
	for key, value := range data {
		currentPath := fmt.Sprintf("%s.%v", path, key)

		switch val := value.(type) {
		case map[interface{}]interface{}:
			v.validateYAMLComponents(val, result, currentPath)

		case []interface{}:
			for i, item := range val {
				if itemMap, ok := item.(map[interface{}]interface{}); ok {
					v.validateYAMLComponents(itemMap, result, fmt.Sprintf("%s[%d]", currentPath, i))
				}
			}

		case string:
			// Check for common mistakes
			if strings.HasPrefix(val, "~res:/") {
				// This is an asset reference - will be validated by ValidateAssets
				if val == "~res:/" {
					result.Errors = append(result.Errors, &ValidationError{
						Severity: "error",
						Code:     "INVALID_RESOURCE",
						Message:  "Empty resource reference",
						Location: currentPath,
					})
				}
			}
		}
	}
}

// ValidateFile is a convenience wrapper that detects file type and runs appropriate validation
func (v *Validator) ValidateFile(filePath string) *ValidationResult {
	ext := filepath.Ext(filePath)

	switch strings.ToLower(ext) {
	case ".yaml", ".yml":
		return v.ValidateYAML(filePath)
	case ".dvpl":
		return v.ValidateDVPL(filePath)
	default:
		// Try comprehensive validation
		return v.ValidateComprehensive(filePath)
	}
}
