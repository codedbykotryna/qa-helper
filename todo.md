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



### 5. Duplicate Game (LOW PRIORITY)
**Goal**: Quick way to create similar game configs

**Implementation Steps**:
- [ ] Add "Duplicate" button in game details view
- [ ] Create `DuplicateGame(gameId string)` method
- [ ] Copy all game data, generate new ID, append " (Copy)" to name
- [ ] Open the duplicated game for editing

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