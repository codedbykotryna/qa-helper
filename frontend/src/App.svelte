<script>
  import { onMount } from 'svelte';
  import { LoadConfig, SaveConfig, OpenURL } from '../wailsjs/go/main/App';
  import QRCode from 'qrcode';

  // Our data
  let games = [];
  let selectedGame = null;
  let previousSelectedGameId = null;
  let showAddForm = false;
  let editMode = false;
  let editingGameId = null;

  // For checkbox selection
  let selectedEnvironmentIndex = null;
  let selectedHeaderKeys = [];

  // For setup management
  let selectedSetup = null;
  let showSaveSetupDialog = false;
  let setupName = '';
  let showSetupList = false;

  // For column visibility
  let showGamesColumn = true;

  // For QR code
  let showQRCode = false;
  let qrCodeDataURL = '';

  // Form data for new game
  let newGame = {
    name: '',
    environments: [{ name: 'Local', url: '' }],
    headers: {},
    staticHeaders: {},
    browsers: ['chrome']
  };

  // Temp variables for adding headers
  let headerKey = '';
  let headerValue = '';
  let staticHeaderKey = '';
  let staticHeaderValue = '';

  // Load config when app starts
  onMount(async () => {
    await loadGames();
  });

  async function loadGames() {
    try {
      const config = await LoadConfig();
      games = config.games || [];
    } catch (error) {
      console.error('Error loading config:', error);
      alert('Error loading games: ' + error);
    }
  }

  function generateId() {
    return 'game-' + Date.now();
  }

  function addEnvironment() {
    newGame.environments = [...newGame.environments, { name: '', url: '' }];
  }

  function removeEnvironment(index) {
    newGame.environments = newGame.environments.filter((_, i) => i !== index);
  }

  function addHeader() {
    if (headerKey && headerValue) {
      newGame.headers = { ...newGame.headers, [headerKey]: headerValue };
      headerKey = '';
      headerValue = '';
    }
  }

  function removeHeader(key) {
    const { [key]: _, ...rest } = newGame.headers;
    newGame.headers = rest;
  }

  function addStaticHeader() {
    if (staticHeaderKey && staticHeaderValue) {
      newGame.staticHeaders = { ...newGame.staticHeaders, [staticHeaderKey]: staticHeaderValue };
      staticHeaderKey = '';
      staticHeaderValue = '';
    }
  }

  function removeStaticHeader(key) {
    const { [key]: _, ...rest } = newGame.staticHeaders;
    newGame.staticHeaders = rest;
  }

  async function saveNewGame() {
    // Validate
    if (!newGame.name.trim()) {
      alert('Please enter a game name');
      return;
    }

    if (newGame.environments.length === 0) {
      alert('Please add at least one environment');
      return;
    }

    // Create game object
    const game = {
      id: generateId(),
      name: newGame.name.trim(),
      environments: newGame.environments.filter(env => env.name && env.url),
      headers: newGame.headers,
      staticHeaders: newGame.staticHeaders,
      browsers: newGame.browsers
    };

    // Add to games list
    games = [...games, game];

    // Save to file
    try {
      await SaveConfig({ games });
      alert('Game saved successfully!');
      
      // Reset form
      resetForm();
      showAddForm = false;
    } catch (error) {
      console.error('Error saving:', error);
      alert('Error saving game: ' + error);
    }
  }

  function resetForm() {
    newGame = {
      name: '',
      environments: [{ name: 'Local', url: '' }],
      headers: {},
      staticHeaders: {},
      browsers: ['chrome']
    };
    headerKey = '';
    headerValue = '';
    staticHeaderKey = '';
    staticHeaderValue = '';
  }

  function cancelAdd() {
    resetForm();
    showAddForm = false;
    editMode = false;
    editingGameId = null;
  }

  async function openURL(url, browser) {
    try {
      await OpenURL(url, browser);
    } catch (error) {
      console.error('Error opening URL:', error);
      alert('Error opening URL: ' + error);
    }
  }

  async function deleteGame(gameId) {
    const gameToDelete = games.find(g => g.id === gameId);
    if (!gameToDelete) return;

    // Show confirmation dialog
    const confirmed = confirm(
      `Are you sure you want to delete "${gameToDelete.name}"?\n\n` +
      `This will permanently remove the game and all its configurations.\n\n` +
      `This action cannot be undone.`
    );

    if (!confirmed) return;

    try {
      // Filter out the game to delete
      games = games.filter(g => g.id !== gameId);

      // Save updated config
      await SaveConfig({ games });

      // Clear selected game if it was the deleted one
      if (selectedGame && selectedGame.id === gameId) {
        selectedGame = null;
      }

      alert('Game deleted successfully!');
    } catch (error) {
      console.error('Error deleting game:', error);
      alert('Error deleting game: ' + error);
    }
  }

  function startEdit(game) {
    editMode = true;
    editingGameId = game.id;
    newGame = {
      name: game.name,
      environments: JSON.parse(JSON.stringify(game.environments)),
      headers: { ...game.headers },
      staticHeaders: { ...(game.staticHeaders || {}) },
      browsers: [...game.browsers]
    };
    showAddForm = true;
  }

  async function updateGame() {
    if (!newGame.name.trim()) {
      alert('Please enter a game name');
      return;
    }

    if (newGame.environments.length === 0) {
      alert('Please add at least one environment');
      return;
    }

    // Update the game
    games = games.map(g => {
      if (g.id === editingGameId) {
        return {
          id: g.id,
          name: newGame.name.trim(),
          environments: newGame.environments.filter(env => env.name && env.url),
          headers: newGame.headers,
          staticHeaders: newGame.staticHeaders,
          browsers: newGame.browsers
        };
      }
      return g;
    });

    // Save to file
    try {
      await SaveConfig({ games });
      alert('Game updated successfully!');

      // Update selectedGame if it was the one being edited
      selectedGame = games.find(g => g.id === editingGameId);

      // Reset form
      resetForm();
      showAddForm = false;
      editMode = false;
      editingGameId = null;
    } catch (error) {
      console.error('Error updating:', error);
      alert('Error updating game: ' + error);
    }
  }

  function copyToClipboard(text) {
    navigator.clipboard.writeText(text).then(() => {
      // Could add a toast notification here instead of alert
      alert('Copied to clipboard!');
    }).catch(err => {
      console.error('Failed to copy:', err);
      alert('Failed to copy to clipboard');
    });
  }

  function selectEnvironment(index) {
    // Only one environment can be selected at a time
    if (selectedEnvironmentIndex === index) {
      selectedEnvironmentIndex = null;
    } else {
      selectedEnvironmentIndex = index;
    }
  }

  function toggleHeaderSelection(key) {
    if (selectedHeaderKeys.includes(key)) {
      selectedHeaderKeys = selectedHeaderKeys.filter(k => k !== key);
    } else {
      selectedHeaderKeys = [...selectedHeaderKeys, key];
    }
  }

  function openSelectedEnvironmentWithHeaders() {
    if (selectedEnvironmentIndex === null) {
      alert('Please select an environment first');
      return;
    }

    const env = selectedGame.environments[selectedEnvironmentIndex];
    const browser = selectedGame.browsers[0] || 'chrome';

    // For now, just open the URL - headers would need browser extension or proxy
    openURL(env.url, browser);

    // Log selected headers for reference
    if (selectedHeaderKeys.length > 0) {
      console.log('Selected headers:', selectedHeaderKeys);
      console.log('Selected environment:', env);
    }
  }

  // Reset selections when changing games and auto-select static headers
  $: if (selectedGame) {
    // Only reset when actually switching to a different game
    const currentGameId = selectedGame ? selectedGame.id : null;
    if (currentGameId !== previousSelectedGameId) {
      selectedEnvironmentIndex = null;
      selectedSetup = null;
      previousSelectedGameId = currentGameId;

      // Initialize setups array if it doesn't exist
      if (!selectedGame.setups) {
        selectedGame.setups = [];
      }

      // Auto-load first setup and show setup list if game has setups
      if (selectedGame.setups && selectedGame.setups.length > 0) {
        showSetupList = true;
        loadSetup(selectedGame.setups[0]);
      } else {
        showSetupList = false;
      }
    }

    // Auto-select all static headers
    if (selectedGame.staticHeaders) {
      selectedHeaderKeys = Object.keys(selectedGame.staticHeaders);
    } else {
      selectedHeaderKeys = [];
    }
  }

  function openSaveSetupDialog() {
    if (selectedEnvironmentIndex === null) {
      alert('Please select an environment first');
      return;
    }
    setupName = '';
    showSaveSetupDialog = true;
  }

  async function saveSetup() {
    if (!setupName.trim()) {
      alert('Please enter a setup name');
      return;
    }

    const envName = selectedGame.environments[selectedEnvironmentIndex].name;

    const setup = {
      id: 'setup-' + Date.now(),
      name: setupName.trim(),
      selectedEnvironmentName: envName,
      selectedHeaderKeys: [...selectedHeaderKeys]
    };

    // Add setup to game
    if (!selectedGame.setups) {
      selectedGame.setups = [];
    }
    selectedGame.setups = [...selectedGame.setups, setup];

    // Update the game in games array
    games = games.map(g => g.id === selectedGame.id ? selectedGame : g);

    try {
      await SaveConfig({ games });
      alert('Setup saved successfully!');
      showSaveSetupDialog = false;
      setupName = '';
    } catch (error) {
      console.error('Error saving setup:', error);
      alert('Error saving setup: ' + error);
    }
  }

  async function updateCurrentSetup() {
    if (!selectedSetup) {
      alert('No setup selected to update');
      return;
    }

    const confirmed = confirm(`Update setup "${selectedSetup.name}" with current selections?`);
    if (!confirmed) return;

    const envName = selectedGame.environments[selectedEnvironmentIndex].name;

    // Update the setup
    selectedGame.setups = selectedGame.setups.map(s => {
      if (s.id === selectedSetup.id) {
        return {
          ...s,
          selectedEnvironmentName: envName,
          selectedHeaderKeys: [...selectedHeaderKeys]
        };
      }
      return s;
    });

    // Update the game in games array
    games = games.map(g => g.id === selectedGame.id ? selectedGame : g);

    try {
      await SaveConfig({ games });
      selectedSetup = selectedGame.setups.find(s => s.id === selectedSetup.id);
      alert('Setup updated successfully!');
    } catch (error) {
      console.error('Error updating setup:', error);
      alert('Error updating setup: ' + error);
    }
  }

  function loadSetup(setup) {
    selectedSetup = setup;

    // Find and select the environment
    const envIndex = selectedGame.environments.findIndex(
      env => env.name === setup.selectedEnvironmentName
    );
    selectedEnvironmentIndex = envIndex !== -1 ? envIndex : null;

    // Load selected headers
    selectedHeaderKeys = [...setup.selectedHeaderKeys];
  }

  async function deleteSetup(setupId) {
    const setupToDelete = selectedGame.setups.find(s => s.id === setupId);
    if (!setupToDelete) return;

    const confirmed = confirm(`Delete setup "${setupToDelete.name}"?`);
    if (!confirmed) return;

    // Remove setup
    selectedGame.setups = selectedGame.setups.filter(s => s.id !== setupId);

    // Update the game in games array
    games = games.map(g => g.id === selectedGame.id ? selectedGame : g);

    try {
      await SaveConfig({ games });
      if (selectedSetup && selectedSetup.id === setupId) {
        selectedSetup = null;
      }
      alert('Setup deleted successfully!');
    } catch (error) {
      console.error('Error deleting setup:', error);
      alert('Error deleting setup: ' + error);
    }
  }

  function toggleStaticHeaderSelection(key) {
    if (selectedHeaderKeys.includes(key)) {
      // Warning when trying to uncheck a static header
      const confirmed = confirm(
        `WARNING: "${key}" is a static header meant to be applied to ALL environments.\n\n` +
        `Are you sure you want to uncheck it? This may cause issues if this header is required.`
      );
      if (confirmed) {
        selectedHeaderKeys = selectedHeaderKeys.filter(k => k !== key);
      }
    } else {
      selectedHeaderKeys = [...selectedHeaderKeys, key];
    }
  }

  async function generateQRCode() {
    if (selectedEnvironmentIndex === null) {
      alert('Please select an environment first');
      return;
    }

    const url = selectedGame.environments[selectedEnvironmentIndex].url;

    try {
      // Generate QR code as data URL
      qrCodeDataURL = await QRCode.toDataURL(url, {
        width: 300,
        margin: 2,
        color: {
          dark: '#000000',
          light: '#FFFFFF'
        }
      });
      showQRCode = true;
    } catch (error) {
      console.error('Error generating QR code:', error);
      alert('Error generating QR code: ' + error);
    }
  }
</script>

<main>
  <h1>BetGames QA Tool</h1>

  <div class="content" class:no-games-column={!showGamesColumn}>
    {#if showGamesColumn}
      <div class="sidebar">
        <div class="sidebar-header">
          <h2>Games ({games.length})</h2>
          <button class="toggle-column-btn" on:click={() => showGamesColumn = false} title="Hide games column">
            ◀
          </button>
        </div>
        <button class="btn-add-game" on:click={() => showAddForm = true}>+ Add New Game</button>
        {#if games.length === 0}
          <p class="empty">No games yet. Click "Add New Game" to create one.</p>
        {:else}
          <ul class="game-list">
            {#each games as game}
              <li class:active={selectedGame === game}>
                <button on:click={() => { selectedGame = game; }} class="game-btn">
                  <span class="game-name-text">{game.name}</span>
                  {#if game.setups && game.setups.length > 0}
                    <span class="setup-count-badge">{game.setups.length}</span>
                  {/if}
                </button>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {:else}
      <button class="show-games-btn" on:click={() => showGamesColumn = true} title="Show games column">
        ▶
      </button>
    {/if}

    {#if showSetupList && selectedGame}
      <div class="setup-list">
        <div class="setup-header">
          <h2>Setups for {selectedGame.name}</h2>
          <button class="toggle-column-btn" on:click={() => showSetupList = false} title="Hide setups column">
            ◀
          </button>
        </div>
        {#if selectedGame.setups && selectedGame.setups.length > 0}
          <ul class="setups">
            {#each selectedGame.setups as setup}
              <li class="setup-item" class:active={selectedSetup === setup}>
                <button on:click={() => loadSetup(setup)} class="setup-button">
                  <span class="setup-name">{setup.name}</span>
                  <span class="setup-env-label">{setup.selectedEnvironmentName}</span>
                </button>
                <button
                  class="delete-setup-btn"
                  on:click|stopPropagation={() => deleteSetup(setup.id)}
                  title="Delete setup"
                >
                  ×
                </button>
              </li>
            {/each}
          </ul>
        {:else}
          <p class="empty">No setups saved yet.</p>
        {/if}
      </div>
    {/if}

    <div class="details">
      {#if showAddForm}
        <!-- ADD/EDIT GAME FORM -->
        <div class="form-container">
          <h2>{editMode ? 'Edit Game' : 'Add New Game'}</h2>
          
          <div class="form-group">
            <label for="gameName">Game Name *</label>
            <input 
              id="gameName"
              type="text" 
              bind:value={newGame.name} 
              placeholder="e.g., Wheel of Fortune"
            />
          </div>

          <div class="form-group">
            <label>Environments *</label>
            {#each newGame.environments as env, i}
              <div class="env-row">
                <input 
                  type="text" 
                  bind:value={env.name} 
                  placeholder="Name (e.g., Local)"
                  class="small"
                />
                <input 
                  type="text" 
                  bind:value={env.url} 
                  placeholder="URL (e.g., http://localhost:3000)"
                  class="large"
                />
                <button 
                  type="button" 
                  class="btn-danger small-btn"
                  on:click={() => removeEnvironment(i)}
                >
                  ×
                </button>
              </div>
            {/each}
            <button type="button" class="btn-secondary" on:click={addEnvironment}>
              + Add Environment
            </button>
          </div>

          <div class="form-group">
            <label>Headers (Optional)</label>
            <div class="header-input">
              <input 
                type="text" 
                bind:value={headerKey} 
                placeholder="Key (e.g., Partner-ID)"
                class="small"
              />
              <input 
                type="text" 
                bind:value={headerValue} 
                placeholder="Value"
                class="small"
              />
              <button type="button" class="btn-secondary" on:click={addHeader}>
                Add
              </button>
            </div>
            
            {#if Object.keys(newGame.headers).length > 0}
              <div class="headers-list">
                {#each Object.entries(newGame.headers) as [key, value]}
                  <div class="header-item">
                    <span><strong>{key}:</strong> {value}</span>
                    <button 
                      type="button" 
                      class="btn-danger small-btn"
                      on:click={() => removeHeader(key)}
                    >
                      ×
                    </button>
                  </div>
                {/each}
              </div>
            {/if}
          </div>

          <div class="form-group">
            <label>Static Headers (Apply to All Environments)</label>
            <div class="header-input">
              <input
                type="text"
                bind:value={staticHeaderKey}
                placeholder="Key (e.g., Authorization)"
                class="small"
              />
              <input
                type="text"
                bind:value={staticHeaderValue}
                placeholder="Value"
                class="small"
              />
              <button type="button" class="btn-secondary" on:click={addStaticHeader}>
                Add
              </button>
            </div>

            {#if Object.keys(newGame.staticHeaders).length > 0}
              <div class="headers-list">
                {#each Object.entries(newGame.staticHeaders) as [key, value]}
                  <div class="header-item">
                    <span><strong>{key}:</strong> {value}</span>
                    <button
                      type="button"
                      class="btn-danger small-btn"
                      on:click={() => removeStaticHeader(key)}
                    >
                      ×
                    </button>
                  </div>
                {/each}
              </div>
            {/if}
          </div>

          <div class="form-group">
            <label>Browser</label>
            <select bind:value={newGame.browsers[0]}>
              <option value="chrome">Chrome</option>
              <option value="firefox">Firefox</option>
              <option value="edge">Edge</option>
              <option value="safari">Safari</option>
            </select>
          </div>

          <div class="form-actions">
            <button type="button" class="btn-primary" on:click={editMode ? updateGame : saveNewGame}>
              {editMode ? 'Update Game' : 'Save Game'}
            </button>
            <button type="button" class="btn-secondary" on:click={cancelAdd}>
              Cancel
            </button>
          </div>
        </div>

      {:else if selectedGame}
        <!-- GAME DETAILS VIEW -->
        <div class="game-header">
          <div class="game-title-row">
            {#if !showSetupList && selectedGame.setups && selectedGame.setups.length > 0}
              <button class="show-setups-btn" on:click={() => showSetupList = true} title="Show setups column">
                ▶
              </button>
            {/if}
            <h2>{selectedGame.name}</h2>
          </div>

          {#if selectedEnvironmentIndex !== null || selectedHeaderKeys.length > 0}
            <div class="selection-summary-inline">
              <div class="selection-info">
                {#if selectedEnvironmentIndex !== null}
                  <div class="url-with-headers">
                    <div>
                      <span class="selection-label">URL:</span>
                      <span class="selection-value">{selectedGame.environments[selectedEnvironmentIndex].url}</span>
                    </div>
                    {#if selectedHeaderKeys.length > 0}
                      <div class="headers-preview">
                        <span class="selection-label">Headers:</span>
                        {#each selectedHeaderKeys as headerKey, i}
                          {@const headerValue = selectedGame.headers?.[headerKey] || selectedGame.staticHeaders?.[headerKey] || ''}
                          <span class="header-tag">
                            {headerKey}: {headerValue}
                          </span>
                        {/each}
                      </div>
                    {/if}
                  </div>
                {/if}
              </div>
              <div class="header-buttons">
                <button
                  class="btn-primary"
                  on:click={openSelectedEnvironmentWithHeaders}
                  disabled={selectedEnvironmentIndex === null}
                >
                  Open
                </button>
                <button
                  class="btn-secondary"
                  on:click={generateQRCode}
                  disabled={selectedEnvironmentIndex === null}
                  title="Generate QR Code"
                >
                  QR Code
                </button>
                <button
                  class="btn-secondary"
                  on:click={openSaveSetupDialog}
                  disabled={selectedEnvironmentIndex === null}
                >
                  Save Setup
                </button>
                {#if selectedSetup}
                  <button
                    class="btn-secondary"
                    on:click={updateCurrentSetup}
                    disabled={selectedEnvironmentIndex === null}
                  >
                    Update "{selectedSetup.name}"
                  </button>
                {/if}
              </div>
            </div>
          {:else}
            <div class="header-buttons">
              <button class="btn-secondary" on:click={() => startEdit(selectedGame)}>
                Edit
              </button>
              <button class="btn-danger" on:click={() => deleteGame(selectedGame.id)}>
                Delete
              </button>
            </div>
          {/if}
        </div>

        <section>
          <h3>Environments (Select One)</h3>
          <ul class="env-list">
            {#each selectedGame.environments as env, index}
              <li class="env-item" class:selected={selectedEnvironmentIndex === index}>
                <label class="checkbox-container">
                  <input
                    type="radio"
                    name="environment"
                    checked={selectedEnvironmentIndex === index}
                    on:change={() => selectEnvironment(index)}
                  />
                  <div class="env-info-checkbox">
                    <strong>{env.name}:</strong>
                    <span class="env-url">{env.url}</span>
                  </div>
                </label>
                <div class="env-actions">
                  <button
                    class="btn-copy"
                    on:click={() => copyToClipboard(env.url)}
                    title="Copy URL to clipboard"
                  >
                    Copy
                  </button>
                  <button
                    class="btn-open"
                    on:click={() => openURL(env.url, selectedGame.browsers[0] || 'chrome')}
                  >
                    Open
                  </button>
                </div>
              </li>
            {/each}
          </ul>
        </section>

        <section>
          <h3>Headers (Environment-Specific - Select Multiple)</h3>
          {#if Object.keys(selectedGame.headers).length > 0}
            <ul class="env-list">
              {#each Object.entries(selectedGame.headers) as [key, value]}
                <li class="env-item" class:selected={selectedHeaderKeys.includes(key)}>
                  <label class="checkbox-container">
                    <input
                      type="checkbox"
                      checked={selectedHeaderKeys.includes(key)}
                      on:change={() => toggleHeaderSelection(key)}
                    />
                    <div class="env-info-checkbox">
                      <strong>{key}:</strong>
                      <span class="env-url">{value}</span>
                    </div>
                  </label>
                  <button
                    class="btn-copy"
                    on:click={() => copyToClipboard(value)}
                    title="Copy value to clipboard"
                  >
                    Copy
                  </button>
                </li>
              {/each}
            </ul>
          {:else}
            <p class="empty">No environment-specific headers configured</p>
          {/if}
        </section>

        <section>
          <h3>Static Headers (Always Applied - Auto-Selected)</h3>
          <p class="static-header-info">⚠️ Static headers are automatically checked and apply to ALL environments. Uncheck only if necessary.</p>
          {#if selectedGame.staticHeaders && Object.keys(selectedGame.staticHeaders).length > 0}
            <ul class="env-list">
              {#each Object.entries(selectedGame.staticHeaders) as [key, value]}
                <li class="env-item static-header-item" class:selected={selectedHeaderKeys.includes(key)}>
                  <label class="checkbox-container">
                    <input
                      type="checkbox"
                      checked={selectedHeaderKeys.includes(key)}
                      on:change={() => toggleStaticHeaderSelection(key)}
                    />
                    <div class="env-info-checkbox">
                      <strong>{key}:</strong>
                      <span class="env-url">{value}</span>
                      {#if selectedHeaderKeys.includes(key)}
                        <span class="badge badge-success">✓ Active</span>
                      {/if}
                    </div>
                  </label>
                  <button
                    class="btn-copy"
                    on:click={() => copyToClipboard(value)}
                    title="Copy value to clipboard"
                  >
                    Copy
                  </button>
                </li>
              {/each}
            </ul>
          {:else}
            <p class="empty">No static headers configured</p>
          {/if}
        </section>

        <section>
          <h3>Browser</h3>
          <p>{selectedGame.browsers.join(', ')}</p>
        </section>

        <!-- QR Code Dialog -->
        {#if showQRCode}
          <section>
            <div class="qr-dialog">
              <h3>Scan QR Code with Phone</h3>
              <div class="qr-code-container">
                {#if qrCodeDataURL}
                  <img src={qrCodeDataURL} alt="QR Code" class="qr-code-image" />
                {/if}
                <p class="qr-url">{selectedGame.environments[selectedEnvironmentIndex].url}</p>
              </div>
              <div class="dialog-buttons">
                <button class="btn-secondary" on:click={() => showQRCode = false}>
                  Close
                </button>
              </div>
            </div>
          </section>
        {/if}

        <!-- Save Setup Dialog -->
        {#if showSaveSetupDialog}
          <section>
            <div class="setup-dialog">
              <h3>Save Setup</h3>
              <div class="form-group">
                <label for="setupName">Setup Name *</label>
                <input
                  id="setupName"
                  type="text"
                  bind:value={setupName}
                  placeholder="e.g., Dev Testing, Production"
                  autofocus
                />
              </div>
              <div class="dialog-buttons">
                <button class="btn-primary" on:click={saveSetup}>
                  Save
                </button>
                <button class="btn-secondary" on:click={() => showSaveSetupDialog = false}>
                  Cancel
                </button>
              </div>
            </div>
          </section>
        {/if}

      {:else}
        <p class="empty">Select a game to view details or add a new game</p>
      {/if}
    </div>
  </div>
</main>

<style>
  main {
    padding: 10px;
    max-width: 1600px;
    margin: 0 auto;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
  }

  h1 {
    margin-bottom: 10px;
    font-size: 24px;
    color: white;
  }

  .btn-add-game {
    width: 100%;
    margin-bottom: 10px;
    background: #28a745;
    padding: 8px 12px;
    font-weight: 600;
  }

  .btn-add-game:hover {
    background: #218838;
  }

  button {
    padding: 10px 20px;
    background: #007bff;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-size: 14px;
  }

  button:hover {
    background: #0056b3;
  }

  .btn-primary {
    background: #28a745;
  }

  .btn-primary:hover {
    background: #218838;
  }

  .btn-secondary {
    background: #6c757d;
  }

  .btn-secondary:hover {
    background: #5a6268;
  }

  .btn-danger {
    background: #dc3545;
  }

  .btn-danger:hover {
    background: #c82333;
  }

  .small-btn {
    padding: 5px 10px;
    font-size: 18px;
    font-weight: bold;
  }

  .content {
    display: grid;
    grid-template-columns: 250px auto 1fr;
    gap: 15px;
    min-height: 500px;
  }

  .content.no-games-column {
    grid-template-columns: auto auto 1fr;
  }

  .sidebar {
    border-right: 1px solid #e0e0e0;
    padding-right: 10px;
  }

  .sidebar-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
  }

  .sidebar h2 {
    font-size: 16px;
    margin: 0;
    color: white;
  }

  .toggle-column-btn {
    padding: 2px 8px;
    background: #6c757d;
    color: white;
    font-size: 14px;
    min-width: auto;
    border-radius: 3px;
  }

  .toggle-column-btn:hover {
    background: #5a6268;
  }

  .show-games-btn {
    padding: 8px 10px;
    background: #007bff;
    color: white;
    font-size: 16px;
    min-width: auto;
    border-radius: 3px;
    position: sticky;
    top: 10px;
    align-self: start;
  }

  .show-games-btn:hover {
    background: #0056b3;
  }

  .game-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .game-list li {
    margin-bottom: 2px;
  }

  .game-list button {
    width: 100%;
    text-align: left;
    background: #f5f5f5;
    color: #333;
    padding: 6px 8px;
    font-size: 13px;
  }

  .game-list li.active button {
    background: #007bff;
    color: white;
    border-left: 3px solid #0056b3;
  }

  .details {
    padding-left: 10px;
  }

  .details h2 {
    margin-top: 0;
    margin-bottom: 10px;
    font-size: 20px;
    color: white;
  }

  section {
    margin-bottom: 20px;
  }

  section p {
    color: white;
  }

  section h3 {
    font-size: 14px;
    margin-bottom: 8px;
    color: white;
  }

  section ul {
    list-style: none;
    padding: 0;
  }

  section li {
    padding: 6px 8px;
    background: #f9f9f9;
    margin-bottom: 4px;
    border-radius: 3px;
    color: #333;
  }

  .empty {
    color: #999;
    font-style: italic;
  }

  /* FORM STYLES */
  .form-container {
    max-width: 700px;
  }

  .form-group {
    margin-bottom: 20px;
  }

  .form-group label {
    display: block;
    margin-bottom: 5px;
    font-weight: 600;
    color: white;
  }

  input[type="text"],
  select {
    padding: 8px;
    border: 1px solid #ddd;
    border-radius: 4px;
    font-size: 14px;
  }

  input[type="text"]:focus,
  select:focus {
    outline: none;
    border-color: #007bff;
  }

  input.small {
    width: 200px;
  }

  input.large {
    flex: 1;
  }

  select {
    width: 200px;
  }

  .env-row {
    display: flex;
    gap: 10px;
    margin-bottom: 10px;
    align-items: center;
  }

  .header-input {
    display: flex;
    gap: 10px;
    margin-bottom: 10px;
  }

  .headers-list {
    margin-top: 10px;
    padding: 10px;
    background: #f9f9f9;
    border-radius: 4px;
  }

  .header-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px;
    background: white;
    margin-bottom: 5px;
    border-radius: 4px;
    color: #333;
  }

  .form-actions {
    display: flex;
    gap: 10px;
    margin-top: 30px;
  }

  /* Game details header with buttons */
  .game-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    gap: 15px;
  }

  .game-title-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .game-header h2 {
    margin: 0;
    font-size: 18px;
  }

  .show-setups-btn {
    padding: 4px 8px;
    background: #007bff;
    color: white;
    font-size: 14px;
    min-width: auto;
    border-radius: 3px;
  }

  .show-setups-btn:hover {
    background: #0056b3;
  }

  .header-buttons {
    display: flex;
    gap: 8px;
    flex-shrink: 0;
  }

  /* Inline selection summary in header */
  .selection-summary-inline {
    display: flex;
    align-items: center;
    gap: 15px;
    flex: 1;
    background: #e8f5e9;
    padding: 8px 12px;
    border-radius: 4px;
    border: 1px solid #28a745;
  }

  .selection-info {
    display: flex;
    align-items: center;
    gap: 10px;
    flex: 1;
    font-size: 13px;
    flex-wrap: wrap;
  }

  .selection-label {
    font-weight: 600;
    color: #333;
  }

  .selection-value {
    color: #0066cc;
    font-weight: 500;
  }

  .url-with-headers {
    display: flex;
    flex-direction: column;
    gap: 6px;
    flex: 1;
  }

  .headers-preview {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .header-tag {
    background: #fff;
    border: 1px solid #28a745;
    padding: 2px 8px;
    border-radius: 3px;
    font-size: 11px;
    color: #333;
    font-weight: 500;
  }

  /* Environment list with Open buttons */
  .env-list {
    list-style: none;
    padding: 0;
  }

  .env-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px;
    background: #f9f9f9;
    margin-bottom: 4px;
    border-radius: 3px;
  }

  .env-info {
    flex: 1;
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .env-url {
    color: #0066cc;
    font-family: monospace;
    font-size: 13px;
  }

  .btn-open {
    padding: 6px 16px;
    background: #007bff;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-size: 13px;
    font-weight: 500;
  }

  .btn-open:hover {
    background: #0056b3;
  }

  .btn-copy {
    padding: 6px 16px;
    background: #6c757d;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-size: 13px;
    font-weight: 500;
  }

  .btn-copy:hover {
    background: #5a6268;
  }

  .env-actions {
    display: flex;
    gap: 8px;
  }

  /* Checkbox styles */
  .checkbox-container {
    display: flex;
    align-items: center;
    gap: 10px;
    flex: 1;
    cursor: pointer;
  }

  .checkbox-container input[type="radio"],
  .checkbox-container input[type="checkbox"] {
    cursor: pointer;
    width: 18px;
    height: 18px;
    margin: 0;
  }

  .env-info-checkbox {
    display: flex;
    gap: 10px;
    align-items: center;
    flex: 1;
  }

  .env-item.selected {
    background: #e3f2fd;
    border-left: 4px solid #007bff;
  }

  /* Selection summary */
  .selection-summary {
    padding: 10px;
    background: #e8f5e9;
    border-radius: 6px;
    border: 2px solid #28a745;
  }

  .selection-summary h3 {
    margin-top: 0;
    margin-bottom: 6px;
    font-size: 14px;
  }

  .selection-summary p {
    margin: 4px 0;
    color: #333;
    font-size: 13px;
  }

  .selection-summary button {
    margin-top: 8px;
  }

  button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  /* Static header specific styles */
  .static-header-info {
    background: #fff3cd;
    border: 1px solid #ffc107;
    border-radius: 3px;
    padding: 6px 8px;
    margin-bottom: 8px;
    color: #856404;
    font-size: 12px;
  }

  .static-header-item {
    background: #fff8e1;
    border-left: 4px solid #ffc107;
  }

  .static-header-item.selected {
    background: #e8f5e9;
    border-left: 4px solid #28a745;
  }

  /* Badge styles */
  .badge {
    padding: 3px 8px;
    border-radius: 12px;
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    margin-left: 10px;
  }

  .badge-success {
    background: #28a745;
    color: white;
  }

  /* Setup count badge on game names */
  .game-name-text {
    flex: 1;
  }

  .setup-count-badge {
    background: #ffc107;
    color: #333;
    padding: 1px 6px;
    border-radius: 8px;
    font-size: 10px;
    font-weight: 600;
    margin-left: 6px;
  }

  .game-list li {
    display: flex;
    align-items: center;
    position: relative;
  }

  .game-btn {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .arrow-icon {
    font-size: 10px;
    width: 14px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  /* Setup list panel */
  .setup-list {
    border-right: 1px solid #e0e0e0;
    padding-right: 10px;
    min-width: 200px;
    max-width: 250px;
  }

  .setup-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;
  }

  .setup-list h2 {
    font-size: 14px;
    margin: 0;
    color: white;
  }

  .setups {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .setup-item {
    margin-bottom: 2px;
    display: flex;
    align-items: center;
  }

  .setup-button {
    flex: 1;
    text-align: left;
    background: #f5f5f5;
    color: #333;
    padding: 6px 8px;
    border-radius: 3px;
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 12px;
  }

  .setup-item.active .setup-button {
    background: #28a745;
    color: white;
  }

  .setup-name {
    font-weight: 600;
    font-size: 12px;
  }

  .setup-env-label {
    font-size: 10px;
    opacity: 0.8;
  }

  .delete-setup-btn {
    padding: 2px 6px;
    background: #dc3545;
    color: white;
    font-size: 14px;
    font-weight: bold;
    margin-left: 4px;
    min-width: 24px;
  }

  .delete-setup-btn:hover {
    background: #c82333;
  }

  /* QR Code dialog */
  .qr-dialog {
    padding: 15px;
    background: #ffffff;
    border-radius: 8px;
    border: 2px solid #007bff;
    max-width: 400px;
  }

  .qr-dialog h3 {
    margin-top: 0;
    margin-bottom: 15px;
    color: #333;
    font-size: 16px;
    text-align: center;
  }

  .qr-code-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    margin-bottom: 15px;
  }

  .qr-code-image {
    width: 300px;
    height: 300px;
    border: 2px solid #e0e0e0;
    border-radius: 8px;
    padding: 10px;
    background: white;
  }

  .qr-url {
    color: #0066cc;
    font-family: monospace;
    font-size: 12px;
    word-break: break-all;
    text-align: center;
    max-width: 300px;
  }

  /* Setup dialog */
  .setup-dialog {
    padding: 10px;
    background: #fff3cd;
    border-radius: 6px;
    border: 2px solid #ffc107;
  }

  .setup-dialog h3 {
    margin-top: 0;
    margin-bottom: 8px;
    color: #333;
    font-size: 14px;
  }

  .setup-dialog input {
    width: 100%;
    max-width: 400px;
  }

  .dialog-buttons {
    display: flex;
    gap: 8px;
    margin-top: 10px;
    justify-content: center;
  }

  .button-group {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
    margin-top: 10px;
  }
</style>