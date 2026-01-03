# Inspector Component Logic Analysis - WoT Blitz Mod Studio

## Executive Summary

The Inspector component in our VS Code-style IDE needs significant improvements to properly display DAVA engine UI control hierarchies. Current implementation only shows basic scalar properties (name, className, visible, enabled, alpha). It lacks support for the component-based architecture that DAVA uses (UIFlowStateComponent, UIFlowViewComponent, UIFlowControllerComponent, UIFlowTransitionComponent) and doesn't handle the complex nested structure of real UI YAML files.

---

## Part 1: DAVA Engine UI Architecture (Reference)

### 1.1 Component-Based System

DAVA UI Flow uses a **component-based architecture** where UI controls have:

```
UIControl (Base)
├── Properties: name, class, size, position, visible, input, pivot, etc.
├── Components: (Attachable to any UIControl)
│   ├── UIFlowStateComponent (marks control as UI Flow state)
│   ├── UIFlowViewComponent (view representation & data binding)
│   ├── UIFlowControllerComponent (behavior logic - C++ or Lua)
│   ├── UIFlowTransitionComponent (state transition rules)
│   ├── Background (rendering)
│   ├── SizePolicy (responsive sizing)
│   ├── Anchor (auto-layout constraints)
│   ├── UIAnimationComponent (animations)
│   └── ... (many more)
└── Children: Nested UIControl instances
```

### 1.2 State Lifecycle

**State Activation Flow:**
```
1. Activate parent states until root
2. Initialize controller with context
3. Load view (async possible) + bind data
4. Append view to container
5. Activate controller with loaded view
```

**State Deactivation:** Reverses the flow

### 1.3 State Types

- **Group**: Can activate without Single/Multiple children (loads common resources)
- **Single**: Only one active at a time (exclusive)
- **Multiple**: Can have multiple active simultaneously

### 1.4 History Behaviors

- **None**: No history tracking
- **Multiple**: Allow multiple history entries
- **Single**: Merge with previous if exists
- **SingleSibling**: Like Single but includes siblings
- **OnlyTop**: Only store if at history stack top

---

## Part 2: Real YAML Structure Analysis

### 2.1 Sample from AimDefault.yaml

```yaml
Header:
    version: 135
ImportedPackages:
- "~res:/UI/Screens/Battle/Shell.yaml"
- "~res:/UI/Screens/Battle/UGN.yaml"

Prototypes:
-   class: "UIControl"
    name: "LayoutProtector"
    size: [300.000000, 300.000000]
    input: false
    components:
        Anchor:
            leftAnchorEnabled: true
            rightAnchorEnabled: true
            topAnchorEnabled: true
            bottomAnchorEnabled: true
    children:
    -   class: "UIControl"
        name: "HitHighlight"
        size: [800.000000, 600.000000]
        visible: false
        input: false
        components:
            Background:
                drawType: "DRAW_FILL"
            Anchor:
                leftAnchorEnabled: true
                rightAnchorEnabled: true
                topAnchorEnabled: true
                bottomAnchorEnabled: true
    -   class: "UIControl"
        customClass: "UISightCursor"
        name: "UISightCursor"
        size: [800.000000, 600.000000]
        input: false
        classes: "sight ammo-type=atgm state=over aim-version=default-aim"
        components:
            UIAnimationComponent:
                animations: "SIGHT_CURSOR_SWITCH_AMMO_ANIM,~res:/UI/Screens/Battle/CursorFadeInOutAnimation.animation"
            Background: {}
            UIOpacityComponent: {}
            SizePolicy:
                horizontalPolicy: "PercentOfParent"
                verticalPolicy: "PercentOfParent"
            StyleSheet:
                styles: "~res:/UI/Screens/Battle/Aims/Aims.style.yaml"
        children:
        -   class: "UIControl"
            name: "arcadeCursor"
            size: [800.000000, 600.000000]
            visible: true
            input: false
            # ... more properties
```

### 2.2 Real Structure Pattern

**Top-level Keys:**
- `Header` (version number)
- `ImportedPackages` (dependencies)
- `Prototypes` (reusable UI templates)
- `Controls` or `Root` (actual UI hierarchy) - *varies by file*
- `StyleSheets` (CSS-like styling)
- `Data` (data binding configurations)

**Per-Control Structure:**
```yaml
class: "UIControl"              # Base class
name: "ControlName"             # Identifier
size: [width, height]           # 2D array
position: [x, y]                # Optional
visible: true/false             # Visibility
input: true/false               # Input handling
pivot: [x, y]                   # Rotation/scale anchor
customClass: "ClassName"        # Derived class
classes: "class1 class2"        # CSS-like classes
components:                     # Attached components
    ComponentName:
        property1: value1
        property2: value2
children:                       # Nested controls
    - class: "UIControl"
      # ... nested control
```

### 2.3 Component Properties by Type

**Background Component:**
```yaml
drawType: "DRAW_FILL"
perPixelAccuracy: "PER_PIXEL_ACCURACY_ENABLED"
frame: 0
```

**Anchor Component:**
```yaml
enabled: true
leftAnchorEnabled: true
rightAnchorEnabled: true
topAnchorEnabled: true
bottomAnchorEnabled: true
hCenterAnchorEnabled: true
vCenterAnchorEnabled: true
```

**SizePolicy Component:**
```yaml
horizontalPolicy: "PercentOfParent"
verticalPolicy: "PercentOfParent"
```

**UIAnimationComponent:**
```yaml
animations: "ANIMATION_NAME,~res:/path/to/animation.animation"
```

---

## Part 3: Current Inspector.svelte Analysis

### 3.1 Current Logic Flow

```
FileSelected
    ↓
Check currentFileType
    ├─ 'yaml': 
    │   ├─ parseYAMLStructure(content)
    │   │   └─ Call Go: ParseYAML(content)
    │   │       └─ Returns parsed YAML as JS object
    │   ├─ renderYAMLStructure(yamlStructure)
    │   │   └─ Return array of {type, key, value, depth} items
    │   └─ Display as property list
    │
    ├─ 'webp':
    │   └─ Show <img src={selectedFile.path} />
    │
    └─ other:
        └─ Show "No inspector available"
```

### 3.2 Current Property Display (Limited)

**Scalar Properties Shown:**
```javascript
const scalarProps = ['name', 'className', 'visible', 'enabled', 'alpha'];
```

**Only 5 properties**, missing:
- `class` (UIControl, UILabel, etc.)
- `customClass` (derived classes)
- `size` (dimensions)
- `position` (coordinates)
- `pivot` (rotation/scale anchor)
- `input` (interactivity)
- `rect` (full bounds)
- `classes` (CSS-like class list)

### 3.3 Current Weaknesses

| Issue | Impact | Severity |
|-------|--------|----------|
| **Missing Core Properties** | Can't see control dimensions, position, or class type | HIGH |
| **No Components Display** | Can't see attached Background, Anchor, SizePolicy, etc. | HIGH |
| **Limited Children Display** | Only shows child count, not hierarchy | HIGH |
| **No Prototype References** | Can't identify prototype inheritance | MEDIUM |
| **No Classes/CSS Display** | Can't see CSS class assignments | MEDIUM |
| **WebP Path Issue** | `selectedFile.path` may be relative; needs VFS URL | MEDIUM |
| **No Error Validation** | Empty fileContent could crash parsing | MEDIUM |
| **No Recursion** | Children are counted but not expanded | HIGH |

### 3.4 Code Flow Issues

**Issue 1: Incomplete Property Coverage**

Current:
```javascript
const scalarProps = ['name', 'className', 'visible', 'enabled', 'alpha'];
```

Missing: `class`, `size`, `position`, `pivot`, `input`, `customClass`, `classes`

**Issue 2: Components Not Handled**

Current code ignores `obj.components` entirely:
```javascript
// renderYAMLStructure() does not check obj.components at all
```

Should handle:
```javascript
if (obj.components) {
    // Display each component and its properties
}
```

**Issue 3: Children Only Counted**

Current:
```javascript
if (obj.children && obj.children.length > 0) {
    items.push({
        type: 'section',
        title: `Children (${obj.children.length})`,
        depth,
    });
    // Then... nothing! Children not rendered
}
```

Should implement:
```javascript
// Recursively render each child control
for (const child of obj.children) {
    items.push(...renderYAMLStructure(child, depth + 1));
}
```

**Issue 4: WebP Image Path**

Current:
```svelte
<img src={selectedFile.path} alt={selectedFile.name} />
```

Problem: `selectedFile.path` is likely a file system path like `/home/user/.../file.webp`, not a URL that the browser can load.

Solution: Use file:// protocol or VFS URL through Go backend.

---

## Part 4: Expected Property Structure

### 4.1 Control Properties (All Types)

```yaml
# Basic Identity
class: "UIControl"              # Type identifier
name: "ControlName"             # Instance name
customClass: "DerivedClass"     # Optional: derived class name
classes: "css class1 class2"    # Optional: CSS-like classes

# Sizing & Positioning
size: [800, 600]                # Width, Height
position: [100, 200]            # Optional: X, Y
pivot: [0.5, 0.5]               # Optional: rotation/scale anchor

# Appearance & Interaction
visible: true                   # Visibility flag
input: true                     # Input handling flag
alpha: 1.0                      # Optional: opacity (0-1)

# Parent Reference
parent: "ParentControl"         # Optional: parent control name

# System Collections
components: {...}               # Component map
children: [...]                 # Child controls
```

### 4.2 Component Structure

```
components: {
    "ComponentName": {
        "property1": value1,
        "property2": value2,
        ...
    },
    "AnotherComponent": {
        ...
    }
}
```

**Common Components:**
- `Background` - Rendering (drawType, frame, perPixelAccuracy)
- `Anchor` - Layout constraints
- `SizePolicy` - Responsive sizing
- `UIAnimationComponent` - Animations
- `UIOpacityComponent` - Opacity handling
- `UIFlowStateComponent` - State management
- `UIFlowViewComponent` - View configuration
- `UIFlowControllerComponent` - Behavior logic
- `UIFlowTransitionComponent` - State transitions
- `StyleSheet` - Style references

---

## Part 5: Recommended Inspector Improvements

### 5.1 Enhanced Property List

**Priority 1 (Must Have):**
```javascript
const essentialProps = [
    'class',        // Control type
    'name',         // Instance identifier
    'customClass',  // Derived class
    'size',         // Dimensions
    'position',     // Coordinates
    'visible',      // Visibility
    'input',        // Input handling
];
```

**Priority 2 (Important):**
```javascript
const layoutProps = [
    'pivot',        // Rotation anchor
    'alpha',        // Opacity
    'classes',      // CSS class list
    'enabled',      // Enable state
    'rect',         // Full bounds
];
```

### 5.2 Component Display Structure

```
Inspector Output:
├─ Control Properties
│  ├─ class: "UISightCursor"
│  ├─ name: "UISightCursor"
│  ├─ customClass: "UISightCursor"
│  ├─ size: [800.000000, 600.000000]
│  ├─ visible: true
│  └─ input: false
├─ Layout
│  ├─ position: (not set)
│  ├─ pivot: (not set)
│  └─ alpha: (not set)
├─ CSS Classes
│  └─ classes: sight ammo-type=atgm state=over aim-version=default-aim
├─ Components (4)
│  ├─ UIAnimationComponent
│  │  └─ animations: SIGHT_CURSOR_SWITCH_AMMO_ANIM,...
│  ├─ Background
│  │  └─ (empty component)
│  ├─ UIOpacityComponent
│  │  └─ (empty component)
│  └─ SizePolicy
│     ├─ horizontalPolicy: PercentOfParent
│     └─ verticalPolicy: PercentOfParent
├─ Children (3)
│  ├─ arcadeCursor [UIControl]
│  ├─ rotateControl [UIControl]
│  └─ sightCursorZoom [UIControl]
```

### 5.3 Recursion Approach

**Tree Navigation:**

```
When user clicks "Children (3)" expandable section:
    ├─ Show first child with collapsible arrow
    ├─ Show second child with collapsible arrow
    └─ Show third child with collapsible arrow

When user clicks child expand arrow:
    └─ Recursively show that child's properties + components + children
```

**Implementation:**
```javascript
function renderYAMLStructure(obj, depth = 0, parentPath = '') {
    // ... existing scalar properties ...
    
    // Components section
    if (obj.components && Object.keys(obj.components).length > 0) {
        items.push({ type: 'section', title: 'Components', depth });
        for (const [compName, compProps] of Object.entries(obj.components)) {
            items.push({ type: 'component', name: compName, props: compProps, depth: depth + 1 });
        }
    }
    
    // Children section
    if (obj.children && obj.children.length > 0) {
        items.push({ type: 'section', title: `Children (${obj.children.length})`, depth });
        for (const child of obj.children) {
            const childItems = renderYAMLStructure(child, depth + 1, `${parentPath}/${obj.name}`);
            items.push(...childItems);
        }
    }
    
    return items;
}
```

---

## Part 6: WebP Image Path Fix

### 6.1 Current Problem

```svelte
<img src={selectedFile.path} alt={selectedFile.name} />
```

Issues:
- `selectedFile.path` is filesystem path: `/home/user/project/file.webp`
- Browser can't load `file://` URLs from HTML img tags (security restriction)
- No VFS abstraction layer being used

### 6.2 Solution Options

**Option A: Use Go Backend (Recommended)**
```svelte
<script>
    import { VFSReadFile } from '../../wailsjs/go/main/App.js';
    
    let imageDataUrl = '';
    
    $: if (selectedFile && currentFileType === 'webp') {
        loadWebPImage();
    }
    
    async function loadWebPImage() {
        try {
            const binaryData = await VFSReadFile(selectedFile.path);
            const blob = new Blob([binaryData], { type: 'image/webp' });
            imageDataUrl = URL.createObjectURL(blob);
        } catch (err) {
            console.error('Failed to load WebP:', err);
        }
    }
</script>

<img src={imageDataUrl} alt={selectedFile.name} />
```

**Option B: Use data: URL**
```javascript
// In Go backend, return base64-encoded image
const base64 = await VFSReadFileBase64(path);
imageDataUrl = `data:image/webp;base64,${base64}`;
```

---

## Part 7: Error Handling Improvements

### 7.1 Current Gaps

```javascript
async function parseYAMLStructure(content) {
    try {
        const pkg = await ParseYAML(content);  // No validation
        yamlStructure = pkg;
        // ...
    }
}
```

Issues:
- No check if `content` is empty
- No validation if `pkg` is valid object
- No check if `pkg` has expected structure

### 7.2 Recommended Validation

```javascript
async function parseYAMLStructure(content) {
    // Validate input
    if (!content || typeof content !== 'string' || content.trim() === '') {
        parseError = 'File content is empty';
        yamlStructure = null;
        return;
    }
    
    try {
        const pkg = await ParseYAML(content);
        
        // Validate output
        if (typeof pkg !== 'object' || pkg === null) {
            parseError = 'YAML parsed to invalid type';
            yamlStructure = null;
            return;
        }
        
        yamlStructure = pkg;
        parseError = '';
    } catch (err) {
        console.error('Failed to parse YAML:', err);
        parseError = `Parse error: ${String(err).substring(0, 100)}`;
        yamlStructure = null;
    }
}
```

---

## Part 8: Summary of Required Changes

### 8.1 Inspector.svelte Changes

| Change | Type | Impact |
|--------|------|--------|
| Add missing properties (class, size, position, input, customClass, classes) | Functional | HIGH |
| Implement component display in renderYAMLStructure() | Functional | HIGH |
| Implement child hierarchy recursion | Functional | HIGH |
| Fix WebP image path using VFS backend | Functional | MEDIUM |
| Add input validation to parseYAMLStructure() | Quality | MEDIUM |
| Improve error messages | UX | LOW |

### 8.2 Go Backend Changes (VFSReadFileBase64)

Optional: Add helper method to return base64-encoded file content for data URLs:

```go
func (a *App) VFSReadFileBase64(filePath string) (string, error) {
    content, err := a.VFSManager.ReadFile(filePath)
    if err != nil {
        return "", err
    }
    return base64.StdEncoding.EncodeToString([]byte(content)), nil
}
```

### 8.3 App.svelte CSS Fix

There's a syntax error at line 232 (extra closing brace):

```css
/* Current (WRONG): */
.section-header {
    padding-left: {item.depth * 12}px;
}
}  /* ← EXTRA BRACE */

/* Should be: */
.section-header {
    padding-left: {item.depth * 12}px;
}
```

---

## Part 9: Implementation Roadmap

### Phase 1: Quick Wins (15 mins)
1. ✅ Fix CSS syntax error in App.svelte
2. ✅ Add input validation to parseYAMLStructure()
3. ✅ Add missing scalar properties

### Phase 2: Core Improvements (45 mins)
1. Implement component display in renderYAMLStructure()
2. Implement child hierarchy recursion
3. Test with real AimDefault.yaml file

### Phase 3: Polish (30 mins)
1. Fix WebP image path handling
2. Improve component property formatting
3. Add collapse/expand UI for sections
4. Test with all file types

---

## Conclusion

The current Inspector component shows only basic properties and ignores the component-based architecture that DAVA engine uses. By implementing the recommended changes, we'll provide modders with a proper property inspector that displays:

✅ Complete control properties (class, size, position, etc.)
✅ All attached components and their settings
✅ Full control hierarchy with recursion
✅ Proper error handling and validation
✅ Correct WebP image preview

This aligns with VS Code's property inspector pattern and provides the deep visibility needed for professional UI modding work.
