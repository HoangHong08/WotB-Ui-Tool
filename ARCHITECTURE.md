# WoT Blitz Mod Studio - VS Code-Style IDE Architecture

## Overview

The application has been redesigned as a professional VS Code-style IDE for modding World of Tanks Blitz UI and graphics. It features transparent DVPL file handling, Monaco Editor integration, and a three-pane layout.

## Architecture

### Backend (Go + Wails v2.11.0)

#### Virtual File System Manager (`backend/vfs/manager.go`)
- **Purpose**: Abstraction layer for transparent file access
- **Key Features**:
  - Transparent DVPL decryption on read
  - Automatic DVPL encryption on write
  - In-memory caching for frequently accessed files
  - Directory listing with file type detection
  - Archive mounting support (planned)

**Public API**:
```go
type Manager struct
func NewManager(rootPath string) *Manager
func (m *Manager) ReadFile(path string) ([]byte, error)
func (m *Manager) WriteFile(path string, content []byte) error
func (m *Manager) ListDir(dirPath string) ([]FileInfo, error)
func (m *Manager) ClearCache()

type FileInfo struct {
    Name     string
    Path     string
    IsDir    bool
    Size     int64
    Modified int64
    Type     string  // "yaml", "webp", "dvpl", "json", etc.
}
```

#### App Bridge (`app.go`)
Enhanced Wails bridge with new VFS methods:
- `VFSListDir(dirPath string) ([]vfs.FileInfo, error)` - List directory
- `VFSReadFile(filePath string) (string, error)` - Read file with DVPL handling
- `VFSWriteFile(filePath string, content string) error` - Write file with DVPL handling
- `SelectFolder() (string, error)` - Native folder picker
- `SelectFile() (string, error)` - Native file picker

### Frontend (Svelte 4 + Vite + Monaco Editor)

#### Layout (`frontend/src/App.svelte`)
3-pane VS Code-style layout:
```
┌─────────────────────────────────────────┐
│ Explorer (20%) │ Editor (50%) │ Inspector (30%) │
├─────────────────────────────────────────┤
│ File tree     │ Monaco Editor   │ Properties   │
│ • Gfx/        │                 │ • Name       │
│ • UI/         │ (YAML, WebP)   │ • Class      │
│ • Configs/    │                 │ • Position   │
│               │                 │ • Size       │
└─────────────────────────────────────────┘
```

**Grid CSS**:
- `grid-template-columns: 20% 50% 30%`
- Dark theme: #1e1e1e background, #252526 sidebar, #007acc accent

#### Components

**Explorer.svelte** (Left Pane)
- File tree with expand/collapse
- File type detection (YAML, WebP, DVPL)
- File selection handler
- Refresh button

**Monaco.svelte** (Center Pane)
- Monaco Editor wrapper component
- Language-aware syntax highlighting
- Save shortcut support (Ctrl+S / Cmd+S)
- Dynamic Monaco CDN loading
- Dark theme applied

**Inspector.svelte** (Right Pane)
- Context-aware property display
- YAML structure viewer for `.yaml` files
- WebP image preview
- Parse error display
- Lightweight (not full deserializer)

### File Type Handling

| Extension | Type   | Handler               |
|-----------|--------|----------------------|
| `.yaml`   | YAML   | Monaco + Inspector    |
| `.webp`   | WebP   | Monaco (hex) + Preview|
| `.dvpl`   | DVPL   | Transparent decrypt   |
| `.sc2`    | DVPL   | Transparent decrypt   |
| `.zip`    | Archive| (Future mounting)     |

### DVPL Encryption/Decryption

Transparent handling via `backend/dvpl/dvpl.go`:
- **Footer Format** (20 bytes, little-endian):
  - 0x00-0x03: uint32 originalSize
  - 0x04-0x07: uint32 compressedSize
  - 0x08-0x0B: uint32 crc32Checksum
  - 0x0C-0x0F: uint32 compressionType (0=none, 1=LZ4)
  - 0x10-0x13: char[4] "DVPL" magic

- **Compression**: LZ4 via `github.com/pierrec/lz4/v4`
- **Automatic fallback**: If compressed > original, stores uncompressed

## Workflow

1. **User launches app** → Folder picker dialog → Sets game data path
2. **Explorer loads** → VFSListDir recursively displays directory tree
3. **User clicks file** → Explorer fires `fileselect` event
4. **App.svelte handles select** → Calls VFSReadFile → Monaco displays content
5. **User edits content** → Monaco emits `change` events
6. **User presses Ctrl+S** → Monaco emits `save` event → Calls VFSWriteFile
7. **VFSWriteFile checks extension** → If `.dvpl`/`.sc2`, encrypts before writing
8. **Inspector updates** → Shows YAML structure or image preview

## Planned Features

- **Archive Mounting**: Expand .zip/.dvpl as virtual folders in Explorer
- **YAML Analyzer**: Lightweight structure parser for right pane
- **Asset Extraction**: Extract frames from WebP atlases
- **Project System**: Save/restore workspace with .project JSON files
- **Diff Viewer**: Compare original vs modified files
- **Search**: Full-text search across project files

## Dependencies

### Backend
- `github.com/wailsapp/wails/v2` - Desktop framework
- `github.com/pierrec/lz4/v4` - LZ4 compression
- `gopkg.in/yaml.v3` - YAML parsing

### Frontend
- `svelte@^4.0.0` - UI framework
- `vite@^5.0.0` - Build tool
- `monaco-editor@^0.50.0` - Code editor

## Configuration

### Wails Configuration (`wails.json`)
- Frontend: Vite + Svelte 4
- Build: Linux x86-64, ARM64, macOS, Windows
- Development: Hot reload enabled

### Vite Configuration (`frontend/vite.config.js`)
- SPA mode
- Svelte preprocessor
- Optimized production build

## Testing

All backend components tested:
- ✅ DVPL encryption/decryption (with reference implementation)
- ✅ YAML parser (6 unit tests)
- ✅ File operations (via VFS manager)
- ✅ Wails bridge methods

## Build & Run

### Development
```bash
npm install
wails dev
```

### Production Build
```bash
wails build
```

Output: `build/bin/wot-blitz-mod-studio`

## Troubleshooting

### DVPL Decryption Issues
- Verify file ends with "DVPL" magic bytes
- Check CRC32 checksum
- Ensure LZ4 decompression success

### Monaco Not Rendering
- Check CDN availability (Monaco uses jsDelivr CDN)
- Verify Svelte component lifecycle (onMount)
- Check browser console for errors

### File Permissions
- Ensure read/write access to game data directory
- Check file ownership on Linux
- Try running with sudo for system directories

## Future Enhancements

1. **Workspace Management**: `.project` JSON files for state persistence
2. **Advanced Inspector**: Scene preview, texture atlases, animation timeline
3. **Collaborative Editing**: Real-time sync via WebSockets
4. **Version Control**: Git integration, diff view
5. **Asset Management**: Batch operations, compression, optimization
