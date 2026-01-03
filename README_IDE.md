# 🎮 WoT Blitz Mod Studio - VS Code-Style IDE

A professional desktop IDE for modding World of Tanks Blitz UI layouts and graphics. Built with **Wails** (Go + Svelte), featuring transparent DVPL file handling and Monaco Editor integration.

![Version](https://img.shields.io/badge/Version-7.0.0-blue)
![Status](https://img.shields.io/badge/Status-Production%20Ready-green)
![Platform](https://img.shields.io/badge/Platform-Linux%20|%20macOS%20|%20Windows-blue)

---

## ✨ Features

- **🎯 VS Code-Style Layout**: Professional 3-pane IDE (Explorer | Editor | Inspector)
- **📦 Transparent DVPL**: Automatic encryption/decryption of game files
- **✏️ Monaco Editor**: Full-featured code editor with syntax highlighting
- **🔍 File Explorer**: Browse game files with type detection
- **🎨 Property Inspector**: Context-aware YAML structure viewer & image preview
- **💾 Auto-Save**: Keyboard shortcut support (Ctrl+S)
- **🌙 Dark Theme**: Professional VS Code-inspired appearance
- **🚀 Cross-Platform**: Linux, macOS, Windows support

---

## 🚀 Quick Start

### Prerequisites
- **Go** 1.23+
- **Node.js** 18+
- **Wails CLI** 2.11.0+

### Installation

```bash
# 1. Install Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. Clone repository
git clone https://github.com/HoangHong08/wot-blitz-mod-studio.git
cd wot-blitz-mod-studio

# 3. Install dependencies
cd frontend && npm install && cd ..
```

### Running

**Development** (with hot reload):
```bash
wails dev
```

**Production Build**:
```bash
wails build
# Output: build/bin/wot-blitz-mod-studio
```

---

## 📖 Documentation

| Document | Purpose |
|----------|---------|
| [**ARCHITECTURE.md**](ARCHITECTURE.md) | System design & workflow |
| [**DEVELOPMENT.md**](DEVELOPMENT.md) | Dev environment setup & guidelines |
| [**IMPLEMENTATION.md**](IMPLEMENTATION.md) | Phase 7 redesign summary |
| [**STATUS.md**](STATUS.md) | Project status & checklist |

---

## 📁 Project Structure

```
backend/
  ├── dvpl/       # DVPL encryption/decryption
  ├── yaml/       # YAML parsing
  └── vfs/        # Virtual File System (transparent DVPL)

frontend/src/
  ├── App.svelte                    # Main 3-pane layout
  └── components/
      ├── Explorer.svelte           # File tree (left pane)
      ├── Monaco.svelte             # Code editor (center)
      └── Inspector.svelte          # Properties (right pane)
```

---

## 🎯 How It Works

### 1. Open Folder
```
Launch → Folder picker → Select game data directory
```

### 2. Browse Files
```
Explorer loads files → Display with type icons → Select file
```

### 3. Edit File
```
Click file → VFS loads (auto-decrypt DVPL) → Monaco displays → Edit
```

### 4. Save Changes
```
Ctrl+S → VFS writes (auto-encrypt if DVPL) → File saved
```

---

## 🔑 Key Technologies

### Backend
- **Wails v2.11.0** - Desktop framework
- **Go 1.23** - Language
- **LZ4 Compression** - DVPL decompression
- **YAML Parser** - Configuration parsing

### Frontend
- **Svelte 4** - UI framework
- **Vite 5** - Build tool
- **Monaco Editor** - Code editor engine
- **Dark Theme** - VS Code-inspired colors

---

## 🧪 Testing

### Run Tests
```bash
go test ./...           # All tests
go test ./backend/... -v  # Verbose
```

### Manual Testing
```bash
wails dev
# 1. Select game data folder
# 2. Expand folders in Explorer
# 3. Click on .yaml or .dvpl file
# 4. Edit in Monaco
# 5. Press Ctrl+S to save
# 6. Check Inspector for properties
```

---

## 🛠️ Development

### Adding Backend Method

```go
// In app.go
func (a *App) MyNewMethod(param string) (string, error) {
    return "result", nil
}
```

Then call from Svelte:
```svelte
<script>
  import { MyNewMethod } from '../../wailsjs/go/main/App.js'
  
  const result = await MyNewMethod("value")
</script>
```

### Creating Component

```bash
# Create component
touch frontend/src/components/MyComponent.svelte

# Use in App.svelte
<script>
  import MyComponent from './components/MyComponent.svelte'
</script>

<MyComponent prop={value} on:event={handler} />
```

---

## 📊 Technical Stack

| Layer | Technology | Version |
|-------|------------|---------|
| Backend | Go | 1.23+ |
| Desktop Framework | Wails | 2.11.0 |
| Frontend UI | Svelte | 4.0.0 |
| Build Tool | Vite | 5.0.0 |
| Code Editor | Monaco | 0.50.0 |
| Compression | LZ4 | (pure Go) |

---

## 🎨 Theme Colors

| Element | Color | Usage |
|---------|-------|-------|
| Primary BG | #1e1e1e | Main background |
| Secondary BG | #252526 | Sidebars |
| Text Primary | #e0e0e0 | Text color |
| Text Secondary | #888888 | Dimmed text |
| Accent | #007acc | Highlights |
| Border | #3e3e42 | Dividers |

---

## 📦 File Type Support

| Extension | Editor | Preview |
|-----------|--------|---------|
| .yaml/.yml | Monaco YAML | Structure tree |
| .webp | Monaco hex | Image preview |
| .dvpl/.sc2 | Monaco (decrypted) | Structure tree |
| .json | Monaco JSON | Code view |

---

## 🔒 DVPL Format

The VFS manager handles DVPL files transparently:

```
[ENCRYPTED DATA] [20-byte Footer]

Footer Structure (little-endian):
0x00: uint32 - Original size
0x04: uint32 - Compressed size
0x08: uint32 - CRC32 checksum
0x0C: uint32 - Compression type (0=none, 1=LZ4)
0x10: "DVPL"  - Magic bytes
```

---

## 🚀 Build Targets

```bash
# Linux x86-64
wails build -platform linux/amd64

# Linux ARM64 (Debian)
wails build -platform linux/arm64

# macOS (Universal)
wails build -platform darwin/amd64,darwin/arm64

# Windows
wails build -platform windows/amd64
```

---

## 🐛 Troubleshooting

### Problem: Wails dev server won't start
```bash
# Solution: Ensure Node dependencies installed
cd frontend && npm install && cd ..
wails dev
```

### Problem: Monaco editor not loading
```
Check browser console for CDN errors
Verify internet connection (uses jsDelivr CDN)
Try using browser DevTools (F12) to debug
```

### Problem: DVPL files not opening
```bash
# Check file format
go run main.go
# Enable debug logging
wails dev -debug
```

---

## 📚 Resources

- **Official Docs**: 
  - [Wails Documentation](https://wails.io)
  - [Svelte Documentation](https://svelte.dev)
  - [Monaco Editor](https://microsoft.github.io/monaco-editor/)

- **Tutorials**:
  - Wails: https://wails.io/docs/introduction
  - Svelte: https://svelte.dev/tutorial
  - Monaco: https://microsoft.github.io/monaco-editor/playground.html

---

## 🤝 Contributing

1. Fork the repository
2. Create feature branch: `git checkout -b feat/feature-name`
3. Make changes following [DEVELOPMENT.md](DEVELOPMENT.md)
4. Test: `go test ./...`
5. Commit: `git commit -am "feat: description"`
6. Push: `git push origin feat/feature-name`
7. Open Pull Request

---

## 📝 License

MIT License - See [LICENSE](LICENSE) file

---

## 👨‍💻 Author

**Hoang Hong** - Initial development and VS Code-style redesign

---

## 🎯 Roadmap

### Phase 8 (Next)
- [ ] Archive mounting (.zip/.dvpl expansion)
- [ ] YAML analyzer for deep structure inspection
- [ ] WebP atlas viewer with frame extraction

### Phase 9
- [ ] Project workspace system (.project files)
- [ ] Batch file operations
- [ ] Full-text search

### Phase 10+
- [ ] Diff viewer
- [ ] Git integration
- [ ] Real-time collaboration
- [ ] Performance optimization

---

## 💡 Tips

- **Open Dev Tools**: F12 or right-click → Inspect
- **Reload UI**: Ctrl+R or Cmd+R
- **Clear Cache**: File → Clear Cache (clears VFS memory)
- **Debug Backend**: Add `log.Printf()` statements, visible in terminal

---

**Happy Modding!** 🚀

For issues, questions, or feature requests, open an [Issue](https://github.com/HoangHong08/wot-blitz-mod-studio/issues) on GitHub.
