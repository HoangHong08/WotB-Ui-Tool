# Development Guide - WoT Blitz Mod Studio

## Project Structure

```
.
├── app.go                          # Wails main app + Go↔JS bridge
├── main.go                         # Wails entry point
├── wails.json                      # Wails configuration
├── go.mod / go.sum                 # Go dependencies
├── backend/
│   ├── dvpl/
│   │   ├── dvpl.go                # DVPL encryption/decryption
│   │   └── dvpl_test.go           # Unit tests
│   ├── yaml/
│   │   ├── types.go               # UI structure definitions
│   │   ├── parser.go              # YAML ↔ struct conversion
│   │   └── parser_test.go         # Unit tests
│   └── vfs/
│       └── manager.go             # Virtual File System (NEW)
├── frontend/
│   ├── package.json               # npm dependencies
│   ├── vite.config.js             # Vite configuration
│   ├── index.html                 # Entry point
│   ├── src/
│   │   ├── main.js               # App initialization
│   │   ├── style.css             # Global styles
│   │   ├── App.svelte            # Main layout (3-pane)
│   │   └── components/
│   │       ├── Explorer.svelte    # File tree (NEW)
│   │       ├── Monaco.svelte      # Code editor (NEW)
│   │       ├── Inspector.svelte   # Properties pane (NEW)
│   │       ├── Toolbar.svelte     # (Legacy - will refactor)
│   │       ├── Sidebar.svelte     # (Legacy - will refactor)
│   │       ├── Editor.svelte      # (Legacy - will refactor)
│   │       └── Preview.svelte     # (Legacy - will refactor)
│   └── wailsjs/                   # Auto-generated Wails bindings
└── build/                         # Build output
    └── bin/                       # Compiled binaries
```

## Setting Up Development Environment

### Prerequisites
- Go 1.23+
- Node.js 18+ (npm 8+)
- Wails CLI 2.11.0+
- Git

### Installation

1. **Install Wails**
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```

2. **Clone repository**
   ```bash
   git clone https://github.com/HoangHong08/wot-blitz-mod-studio.git
   cd wot-blitz-mod-studio
   ```

3. **Install frontend dependencies**
   ```bash
   cd frontend
   npm install
   cd ..
   ```

4. **Verify installation**
   ```bash
   go version  # Should be 1.23+
   node -v    # Should be 18+
   npm -v     # Should be 8+
   wails version
   ```

## Development Workflow

### Running Development Server

```bash
wails dev
```

This will:
- Start Wails dev server on http://localhost:34115
- Enable hot reload for frontend changes
- Enable Go file watching (restart required for backend changes)

### Making Changes

#### Backend Changes (Go)
1. Edit file in `backend/` or `app.go`
2. Restart dev server (Wails watches but requires reload for bridge changes)
3. Frontend automatically re-connects

#### Frontend Changes (Svelte)
1. Edit `.svelte` file in `frontend/src/`
2. Hot reload automatically applies changes
3. No restart needed

#### Adding New Backend Methods
1. Add method to `App` struct in `app.go`
2. Method must be exported (capitalized)
3. Run `wails dev` to regenerate TypeScript bindings
4. Check `frontend/wailsjs/go/main/App.d.ts` for new method signature
5. Use in Svelte: `import { MyNewMethod } from '../../wailsjs/go/main/App.js'`

#### Adding New Components
1. Create `frontend/src/components/MyComponent.svelte`
2. Import in `App.svelte`:
   ```svelte
   import MyComponent from './components/MyComponent.svelte'
   ```
3. Use in markup:
   ```svelte
   <MyComponent {prop} on:event={handler} />
   ```

## Testing

### Run Go Tests
```bash
go test ./backend/dvpl -v
go test ./backend/yaml -v
go test ./backend/vfs -v
go test ./... -v
```

### Test Coverage
```bash
go test ./... -cover
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Testing DVPL
```bash
# Test with actual game files
go test ./backend/dvpl -v -run TestDecryptDVPL
```

### Frontend Testing (Future)
```bash
npm test  # When Jest/Vitest is configured
```

## Building for Production

### Linux x86-64
```bash
wails build -platform linux/amd64 -o wot-blitz-mod-studio
```

### Linux ARM64 (Debian)
```bash
wails build -platform linux/arm64 -o wot-blitz-mod-studio-arm64
```

### macOS (Intel + Apple Silicon)
```bash
wails build -platform darwin/amd64,darwin/arm64 -o wot-blitz-mod-studio
```

### Windows
```bash
wails build -platform windows/amd64 -o wot-blitz-mod-studio.exe
```

### All Platforms
```bash
wails build -skipFrontend  # Build Go only
```

### Output Location
- Binary: `build/bin/`
- Installer: `build/installer/`
- Metadata: `build/appdata/`

## Code Style & Conventions

### Go
- Use `gofmt` for formatting
- Follow [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Error handling: Return error as last return value
- Comments: Start with function/type name for exported items

### Svelte/JavaScript
- Use Prettier (configured in package.json)
- Variable naming: camelCase
- Component naming: PascalCase
- Props: Use destructuring in component declaration
- Events: Use createEventDispatcher for custom events

### CSS
- Use CSS Grid for layouts
- CSS Variables for theming:
  ```css
  --bg-primary: #1e1e1e;
  --bg-secondary: #252526;
  --text-primary: #e0e0e0;
  --accent: #007acc;
  ```

## Working with DVPL Files

### Understanding DVPL Format

DVPL files have a 20-byte footer:
```
[ENCRYPTED DATA] [FOOTER 20 BYTES]

Footer structure (little-endian):
Offset 0x00: uint32 - Original uncompressed size
Offset 0x04: uint32 - Compressed size
Offset 0x08: uint32 - CRC32 checksum
Offset 0x0C: uint32 - Compression type (0=none, 1=LZ4)
Offset 0x10: char[4] - Magic "DVPL"
```

### Reading DVPL Files

```go
// VFS manager handles transparently
data, err := vfsManager.ReadFile("Gfx/Screens/LobbyScreen.dvpl")
if err != nil {
    log.Fatal(err)
}
// data is now DECRYPTED content
```

### Writing DVPL Files

```go
// VFS manager handles transparently
err := vfsManager.WriteFile("Gfx/Screens/LobbyScreen.dvpl", yamlContent)
if err != nil {
    log.Fatal(err)
}
// File is automatically ENCRYPTED before writing
```

## Debugging

### Frontend Debugging
1. Open browser DevTools (F12)
2. Check Console tab for JavaScript errors
3. Use debugger statement or breakpoints
4. React Devtools extension helpful for component inspection

### Backend Debugging
1. Add logging with `log.Printf()` or `fmt.Println()`
2. Run `wails dev` to see output
3. Or use Delve debugger:
   ```bash
   dlv debug ./cmd/backend
   break main.main
   continue
   ```

### Wails Debugging
1. Enable debug logging:
   ```bash
   wails dev -debug
   ```
2. Check Wails bridge calls in browser DevTools Network tab

### VFS Debugging
```go
// Add to app.go
func (a *App) DebugVFS(path string) (string, error) {
    info, err := a.vfsManager.ReadFile(path)
    if err != nil {
        return "", err
    }
    log.Printf("VFS Read: %s (%d bytes)", path, len(info))
    return string(info), nil
}
```

## Common Issues & Solutions

### Issue: Wails CLI not found
```bash
# Solution: Add $GOPATH/bin to $PATH
export PATH=$PATH:$(go env GOPATH)/bin
```

### Issue: Monaco Editor not loading
```
# Solutions:
1. Check CDN availability (jsDelivr)
2. Verify loader.config() in Monaco.svelte
3. Check browser console for 404 errors
```

### Issue: DVPL files not decrypting
```go
// Debug DVPL format
func debugDVPL(data []byte) {
    if len(data) < 20 {
        log.Println("Too small for DVPL")
        return
    }
    magic := string(data[len(data)-4:])
    log.Printf("Magic: %s\n", magic)
    
    if magic == "DVPL" {
        log.Println("Valid DVPL footer found")
    }
}
```

### Issue: Frontend changes not hot-reloading
```bash
# Solution: Restart dev server
wails dev
```

### Issue: Wails bridge methods not appearing
```bash
# Solution: Regenerate bindings
rm -rf frontend/wailsjs
wails dev
# Bindings auto-generate on startup
```

## Performance Optimization

### Backend
1. **Cache DVPL Decryption**: VFS manager caches decrypted content
2. **Lazy Loading**: Only decrypt when file is accessed
3. **Directory Traversal**: Limit recursion depth (currently 5 levels)

### Frontend
1. **Monaco Editor**: Use Vite's code splitting
2. **Component Lazy Loading**: Use Svelte's `{#await}` for async components
3. **CSS Optimization**: Minify in production build

### Build Optimization
```bash
# Optimize frontend build
npm run build  # Already optimized via Vite

# Optimize Go build
wails build -upx
```

## Contributing

1. Create feature branch: `git checkout -b feat/feature-name`
2. Make changes following style guide
3. Test thoroughly: `go test ./...`
4. Commit with descriptive message
5. Push and create pull request

## Resources

- [Wails Documentation](https://wails.io)
- [Svelte Documentation](https://svelte.dev)
- [Monaco Editor](https://microsoft.github.io/monaco-editor/)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [YAML Specification](https://yaml.org/spec/)
