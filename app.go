package main

import (
	"context"
	"encoding/json" // NEW: For converting to/from JSON
	"fmt"
	"os"            // NEW: For file operations
	"os/exec"       // NEW: For launching browsers
	"path/filepath" // NEW: For file paths
	"runtime"       // NEW: For detecting OS
)

// App struct
type App struct {
	ctx context.Context
}

type Environment struct {
	Name string `json:"name"` // The label (e.g., "Staging")
	URL  string `json:"url"`  // The actual URL
}

// Config represents the entire configuration - all games
type Config struct {
	Games []Game `json:"games"` // List of all games
}

// Setup represents a saved configuration state
type Setup struct {
	ID                      string   `json:"id"`                      // Unique ID for the setup
	Name                    string   `json:"name"`                    // Setup name (e.g., "Dev Testing")
	SelectedEnvironmentName string   `json:"selectedEnvironmentName"` // Name of selected environment
	SelectedHeaderKeys      []string `json:"selectedHeaderKeys"`      // List of selected header keys (kept for backward compatibility)
	SelectedQueryParamKeys  []string `json:"selectedQueryParamKeys"`  // List of selected query param keys
}

// Game represents one game with all its environments and settings
type Game struct {
	ID                 string            `json:"id"`                 // Unique ID for the game
	Name               string            `json:"name"`               // Game name (e.g., "Wheel of Fortune")
	Environments       []Environment     `json:"environments"`       // List of URLs (local, staging, prod)
	Headers            map[string]string `json:"headers"`            // HTTP headers (kept for backward compatibility)
	StaticHeaders      map[string]string `json:"staticHeaders"`      // Static headers (kept for backward compatibility)
	QueryParams        map[string]string `json:"queryParams"`        // Query parameters (key-value pairs) - environment-specific
	StaticQueryParams  map[string]string `json:"staticQueryParams"`  // Static query params that apply to all environments
	Browsers           []string          `json:"browsers"`           // Which browsers to open (chrome, firefox, etc)
	Setups             []Setup           `json:"setups"`             // Saved setup configurations
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// getConfigPath returns the path where we save the config file
func (a *App) getConfigPath() (string, error) {
	// Get user's home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// Create path: ~/betgames-qa-tool/config.json
	configDir := filepath.Join(homeDir, "betgames-qa-tool")

	// Create directory if it doesn't exist
	err = os.MkdirAll(configDir, 0755)
	if err != nil {
		return "", err
	}

	return filepath.Join(configDir, "config.json"), nil
}

// LoadConfig loads the configuration from file
func (a *App) LoadConfig() (Config, error) {
	configPath, err := a.getConfigPath()
	if err != nil {
		return Config{}, err
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return Config{Games: []Game{}}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, err
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}

// SaveConfig saves the configuration to file
func (a *App) SaveConfig(config Config) error {
	configPath, err := a.getConfigPath()
	if err != nil {
		return err
	}

	// Convert Config struct to JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	err = os.WriteFile(configPath, data, 0644)
	return err
}

// TestConfig is a test method we'll remove later
func (a *App) TestConfig() string {
	testGame := Game{
		ID:   "game-1",
		Name: "Wheel of Fortune",
		Environments: []Environment{
			{Name: "Local", URL: "http://localhost:3000/wheel"},
			{Name: "Staging", URL: "https://staging.betgames.tv/wheel"},
		},
		Headers: map[string]string{
			"Partner-ID": "12345",
			"Auth-Token": "secret-token",
		},
		Browsers: []string{"chrome"},
	}

	config := Config{
		Games: []Game{testGame},
	}

	// Remove the & here
	err := a.SaveConfig(config)
	if err != nil {
		return "Error saving: " + err.Error()
	}

	loadedConfig, err := a.LoadConfig()
	if err != nil {
		return "Error loading: " + err.Error()
	}

	return fmt.Sprintf("Success! Loaded %d game(s)", len(loadedConfig.Games))
}

// OpenURL opens a URL in the specified browser
func (a *App) OpenURL(url string, browser string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// Windows browser commands
		switch browser {
		case "chrome":
			cmd = exec.Command("cmd", "/c", "start", "chrome", url)
		case "firefox":
			cmd = exec.Command("cmd", "/c", "start", "firefox", url)
		case "edge":
			cmd = exec.Command("cmd", "/c", "start", "msedge", url)
		case "safari":
			// Safari is not available on Windows
			return fmt.Errorf("Safari is not available on Windows")
		default:
			// Default to system default browser
			cmd = exec.Command("cmd", "/c", "start", url)
		}
	case "darwin":
		// macOS browser commands
		switch browser {
		case "chrome":
			cmd = exec.Command("open", "-a", "Google Chrome", url)
		case "firefox":
			cmd = exec.Command("open", "-a", "Firefox", url)
		case "edge":
			cmd = exec.Command("open", "-a", "Microsoft Edge", url)
		case "safari":
			cmd = exec.Command("open", "-a", "Safari", url)
		default:
			// Default to system default browser
			cmd = exec.Command("open", url)
		}
	case "linux":
		// Linux browser commands
		switch browser {
		case "chrome":
			cmd = exec.Command("google-chrome", url)
		case "firefox":
			cmd = exec.Command("firefox", url)
		case "edge":
			cmd = exec.Command("microsoft-edge", url)
		case "safari":
			// Safari is not available on Linux
			return fmt.Errorf("Safari is not available on Linux")
		default:
			// Default to xdg-open
			cmd = exec.Command("xdg-open", url)
		}
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	// Start the command (don't wait for it to complete)
	err := cmd.Start()
	if err != nil {
		return fmt.Errorf("failed to open URL in %s: %w", browser, err)
	}

	return nil
}
