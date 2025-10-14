# BetGames QA Tool - TODO List

## 🎯 Current Status
✅ Project setup complete
✅ Data structures defined (Game, Environment, Config)
✅ File storage (save/load JSON config)
✅ Basic UI with game list
✅ Add new game form
✅ View game details

---

## 🚀 Priority Features to Implement

### 1. Open URLs in Browser (HIGH PRIORITY)
**Goal**: Add functionality to open game URLs in specified browsers

**Implementation Steps**:
- [ ] Create `OpenURL(url string, browser string)` method in `app.go`
- [ ] Use Go's `os/exec` package to launch browsers
- [ ] Support multiple browsers:
  - Chrome: `chrome.exe` (Windows), `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome` (macOS)
  - Firefox: `firefox.exe` (Windows), `/Applications/Firefox.app/Contents/MacOS/firefox` (macOS)
  - Edge: `msedge.exe` (Windows)
  - Safari: `open -a Safari` (macOS)
- [ ] Add "Open All" button in UI that opens all environments for a game
- [ ] Add individual "Open" buttons next to each environment URL
- [ ] Handle browser not installed errors gracefully

**Files to Modify**:
- `app.go` - Add browser opening logic
- `frontend/src/App.svelte` - Add UI buttons

**Example Go Code**:
```go
func (a *App) OpenURL(url string, browser string) error {
    var cmd *exec.Cmd
    
    switch runtime.GOOS {
    case "windows":
        switch browser {
        case "chrome":
            cmd = exec.Command("cmd", "/c", "start", "chrome", url)
        case "firefox":
            cmd = exec.Command("cmd", "/c", "start", "firefox", url)
        // ... other browsers
        }
    case "darwin":
        // macOS commands
    }
    
    return cmd.Start()
}
```

---

### 2. Edit Existing Games (HIGH PRIORITY)
**Goal**: Allow users to modify saved game configurations

**Implementation Steps**:
- [ ] Add "Edit" button in game details view
- [ ] Create `UpdateGame(game Game)` method in `app.go`
- [ ] Reuse the add game form for editing
- [ ] Pre-populate form with existing game data
- [ ] Update the game in the games array and save

**Files to Modify**:
- `app.go` - Add `UpdateGame` method
- `frontend/src/App.svelte` - Add edit mode to form

---

### 3. Delete Games (MEDIUM PRIORITY)
**Goal**: Remove games from configuration

**Implementation Steps**:
- [ ] Add "Delete" button in game details view
- [ ] Show confirmation dialog before deleting
- [ ] Create `DeleteGame(gameId string)` method in `app.go`
- [ ] Filter out the game and save config
- [ ] Clear `selectedGame` if deleted game was selected

**Files to Modify**:
- `app.go` - Add `DeleteGame` method
- `frontend/src/App.svelte` - Add delete button and confirmation

---

### 4. Custom Headers in Browser (MEDIUM PRIORITY)
**Goal**: Apply configured headers when opening URLs

**Note**: This is complex - browsers don't allow setting headers via command line

**Options**:
- [ ] Option A: Create browser extension (Chrome/Firefox) that reads headers from config
- [ ] Option B: Use Selenium/Puppeteer to launch browser with headers
- [ ] Option C: Create simple proxy server that adds headers
- [ ] Document in README that headers are for reference only (easier solution)

---

### 5. Duplicate Game (LOW PRIORITY)
**Goal**: Quick way to create similar game configs

**Implementation Steps**:
- [ ] Add "Duplicate" button in game details view
- [ ] Create `DuplicateGame(gameId string)` method
- [ ] Copy all game data, generate new ID, append " (Copy)" to name
- [ ] Open the duplicated game for editing

---

### 6. Import/Export Configuration (LOW PRIORITY)
**Goal**: Share configurations between team members

**Implementation Steps**:
- [ ] Add "Export Config" button - saves config.json to user-selected location
- [ ] Add "Import Config" button - loads config.json from file
- [ ] Create `ExportConfig()` and `ImportConfig(path string)` methods
- [ ] Use Wails runtime for file dialogs

**Wails Runtime Example**:
```go
import "github.com/wailsapp/wails/v2/pkg/runtime"

func (a *App) ExportConfig() error {
    path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
        Title: "Export Configuration",
        DefaultFilename: "betgames-config.json",
    })
    // ... save to path
}
```

---

### 7. Search/Filter Games (LOW PRIORITY)
**Goal**: Quickly find games when list is long

**Implementation Steps**:
- [ ] Add search input above game list
- [ ] Filter games by name as user types
- [ ] Use Svelte's reactive statements for filtering

---

### 8. Multiple Browser Support per Game (LOW PRIORITY)
**Goal**: Open game in multiple browsers simultaneously

**Implementation Steps**:
- [ ] Change `browsers` from single value to multi-select
- [ ] Update UI to show checkboxes for browsers
- [ ] Loop through selected browsers when opening

---

### 9. Game Categories/Tags (LOW PRIORITY)
**Goal**: Organize games into categories

**Implementation Steps**:
- [ ] Add `category` field to Game struct
- [ ] Add category dropdown in form
- [ ] Group games by category in sidebar

---

### 10. Dark Mode (LOW PRIORITY)
**Goal**: Add dark theme option

**Implementation Steps**:
- [ ] Create dark theme CSS variables
- [ ] Add theme toggle button
- [ ] Save preference to localStorage or config
- [ ] Apply theme class to root element

---


## 🐛 Known Issues to Fix

- [ ] Form validation: Prevent saving games with empty URLs
- [ ] Better error messages when config file is corrupted
- [ ] Handle very long game names in sidebar (ellipsis)
- [ ] Add loading state when saving/loading config

---

## 🎨 UI/UX Improvements

- [ ] Add icons to buttons (open, edit, delete)
- [ ] Improve mobile/small screen responsiveness
- [ ] Add tooltips to explain features
- [ ] Add keyboard shortcuts (Ctrl+N for new game, etc.)
- [ ] Add success/error toast notifications instead of alerts
- [ ] Smooth animations for form show/hide

---

## 📦 Packaging & Distribution

- [ ] Create installer for Windows (using Wails' built-in NSIS support)
- [ ] Create .dmg for macOS
- [ ] Add application icon
- [ ] Setup GitHub Actions for automated builds
- [ ] Create release notes template

---

## 📚 Documentation

- [ ] Add screenshots to README
- [ ] Create user guide with GIFs/videos
- [ ] Document common workflows
- [ ] Add FAQ section
- [ ] Create developer setup guide for contributors

---

## 🧪 Testing

- [ ] Add unit tests for Go backend functions
- [ ] Add integration tests for file operations
- [ ] Test cross-platform builds (Windows, macOS, Linux)
- [ ] Test with large number of games (performance)

---

## Use with Claude Code

To use this TODO with Claude Code:

```bash
# In your terminal
claude-code "Implement feature #1: Open URLs in browser. Follow the implementation steps in TODO.md"
```

Or:

```bash
claude-code "Fix issue: Add form validation to prevent empty URLs"
```

Each task is designed to be:
- **Clear**: Specific goal and steps
- **Self-contained**: Can be done independently
- **Testable**: Clear definition of "done"
- **Documented**: Files to modify and example code provided