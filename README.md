# BetGames QA Tool

A desktop application for QA engineers to manage and quickly open multiple game environments in different browsers with custom headers.

## 🎯 Purpose

This tool helps QA engineers at BetGames to:
- Manage multiple game configurations
- Store different environment URLs (Local, Staging, Production)
- Configure custom HTTP headers per game
- Quickly open games in specified browsers
- Share configurations across team members

## 🛠️ Tech Stack

- **Backend**: Go (Golang)
- **Frontend**: Svelte
- **Framework**: Wails v2 (Desktop Application Framework)
- **Platform**: Cross-platform (Windows, macOS, Linux)

## 📋 Prerequisites

- Go 1.21 or higher ([download](https://go.dev/dl/))
- Node.js 16+ ([download](https://nodejs.org/))
- Wails CLI v2 ([installation guide](https://wails.io/docs/gettingstarted/installation))

### Installing Wails

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Verify installation:
```bash
wails doctor
```

## 🚀 Getting Started

### Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd betgames-qa-tool

# Install frontend dependencies
cd frontend
npm install
cd ..
```

### Development

Run in development mode with hot reload:

```bash
wails dev
```

This will:
- Compile the Go backend
- Start the Svelte dev server
- Open the application window
- Enable hot reload for both frontend and backend changes

### Building for Production

Build for your current platform:

```bash
wails build
```

The compiled application will be in the `build/bin/` directory.

#### Cross-compile for macOS (from Windows)

```bash
wails build -platform darwin/amd64
wails build -platform darwin/arm64  # For Apple Silicon
```

#### Cross-compile for Windows (from macOS)

```bash
wails build -platform windows/amd64
```

## 📁 Project Structure

```
betgames-qa-tool/
├── main.go                 # Application entry point
├── app.go                  # Backend logic and API
├── frontend/
│   ├── src/
│   │   ├── App.svelte     # Main UI component
│   │   └── assets/        # CSS and images
│   ├── wailsjs/           # Auto-generated Go bindings
│   └── package.json
├── build/
│   └── bin/               # Compiled applications
└── README.md
```

## 💾 Data Storage

Configuration is stored as JSON at:
- **Windows**: `C:\Users\<username>\betgames-qa-tool\config.json`
- **macOS**: `/Users/<username>/betgames-qa-tool/config.json`
- **Linux**: `/home/<username>/betgames-qa-tool/config.json`

### Configuration Format

```json
{
  "games": [
    {
      "id": "game-1234567890",
      "name": "Wheel of Fortune",
      "environments": [
        {
          "name": "Local",
          "url": "http://localhost:3000/wheel"
        },
        {
          "name": "Staging",
          "url": "https://staging.betgames.tv/wheel"
        }
      ],
      "headers": {
        "Partner-ID": "12345",
        "Auth-Token": "secret-token"
      },
      "browsers": ["chrome"]
    }
  ]
}
```

## 🎮 Usage

### Adding a New Game

1. Click **"+ Add New Game"**
2. Enter game name
3. Add environments (URL + name)
4. Optionally add custom headers
5. Select browser
6. Click **"Save Game"**

### Viewing Game Details

- Click on any game in the sidebar to view its configuration
- See all environments, headers, and browser settings

### Opening Games (Coming Soon)

- Select a game
- Click "Open All Environments"
- All URLs will open in the specified browser with configured headers

## 🔧 Development Guide

### Adding New Backend Methods

1. Add method to `App` struct in `app.go`:
```go
func (a *App) YourMethod() string {
    return "Hello from Go!"
}
```

2. Wails will auto-generate JavaScript bindings on next `wails dev`

3. Import in Svelte:
```javascript
import { YourMethod } from '../wailsjs/go/main/App';

const result = await YourMethod();
```

### Key Go Concepts Used

- **Structs**: Custom data types (Game, Environment, Config)
- **Slices**: Dynamic arrays for storing lists
- **Maps**: Key-value pairs for headers
- **JSON Marshal/Unmarshal**: Converting between Go structs and JSON
- **File I/O**: Reading/writing configuration files

### Key Svelte Concepts Used

- **Reactive Variables**: `let games = []` - updates UI automatically
- **Conditionals**: `{#if condition}...{/if}`
- **Loops**: `{#each items as item}...{/each}`
- **Event Handlers**: `on:click={handler}`
- **Two-way Binding**: `bind:value={variable}`

## 🐛 Troubleshooting

### Bindings Not Generated

If you get "X is not exported" errors:

```bash
# Clean and regenerate
wails dev -clean
```

### Frontend Not Loading

```bash
cd frontend
npm install
cd ..
wails dev
```

### Can't Build for macOS from Windows

You need:
1. Docker Desktop installed
2. Or use GitHub Actions for cross-platform builds

## 📝 License

[Add your license here]

## 👥 Contributing

[Add contribution guidelines]

## 🙋 Support

For issues or questions, please [create an issue](link-to-issues) or contact the team.

## 📚 Resources

- [Wails Documentation](https://wails.io/docs/introduction)
- [Go Documentation](https://go.dev/doc/)
- [Svelte Tutorial](https://svelte.dev/tutorial)
- [Svelte Documentation](https://svelte.dev/docs)


## 🍎 macOS Setup

### One-Time Setup

Run the setup script:
```bash
chmod +x mac-setup.sh
./mac-setup.sh
```

Or install manually:
1. Install [Homebrew](https://brew.sh)
2. Install dependencies: `brew install go node`
3. Install Wails: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
4. Install Xcode tools: `xcode-select --install`

### Building
```bash
cd frontend && npm install && cd ..
wails build
open build/bin/betgames-qa-tool.app
```

### Development
```bash
wails dev
```