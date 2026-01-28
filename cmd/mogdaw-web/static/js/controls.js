// MogDAW Controls - Mute/Solo/Volume handlers and keyboard shortcuts

import { state } from './state.js';
import { ws } from './websocket.js';
import { game } from './game/index.js';

class ControlsManager {
  constructor() {
    this.keyboardShortcuts = new Map();
  }

  init() {
    this.setupKeyboardShortcuts();
    this.setupGlobalControls();
  }

  setupKeyboardShortcuts() {
    // Define shortcuts
    this.keyboardShortcuts.set('Space', {
      description: 'Play/Stop',
      action: () => this.togglePlayback(),
    });

    this.keyboardShortcuts.set('KeyC', {
      description: 'Toggle Chat',
      modifier: 'meta', // Cmd on Mac, Ctrl on Windows/Linux
      action: () => this.toggleChat(),
    });

    this.keyboardShortcuts.set('KeyF', {
      description: 'Toggle Fast Mode',
      modifier: 'meta',
      action: () => ws.sendFastModeToggle(),
    });

    this.keyboardShortcuts.set('Escape', {
      description: 'Close Chat / Deselect',
      action: () => this.handleEscape(),
    });

    this.keyboardShortcuts.set('KeyM', {
      description: 'Mute Selected Track',
      action: () => this.muteSelectedTrack(),
    });

    this.keyboardShortcuts.set('KeyS', {
      description: 'Solo Selected Track',
      action: () => this.soloSelectedTrack(),
    });

    this.keyboardShortcuts.set('Delete', {
      description: 'Delete Selected Track',
      action: () => this.deleteSelectedTrack(),
    });

    this.keyboardShortcuts.set('Backspace', {
      description: 'Delete Selected Track',
      action: () => this.deleteSelectedTrack(),
    });

    this.keyboardShortcuts.set('KeyG', {
      description: 'Enter Game Mode',
      action: () => this.enterGame(),
    });

    // Bind keyboard listener
    document.addEventListener('keydown', (e) => this.handleKeyDown(e));
  }

  handleKeyDown(e) {
    // Ignore if typing in input
    if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
      // Allow Escape to blur input
      if (e.code === 'Escape') {
        e.target.blur();
      }
      return;
    }

    const shortcut = this.keyboardShortcuts.get(e.code);
    if (!shortcut) return;

    // Check modifier requirement
    const isMac = navigator.platform.toUpperCase().indexOf('MAC') >= 0;
    const modifierPressed = isMac ? e.metaKey : e.ctrlKey;

    if (shortcut.modifier === 'meta' && !modifierPressed) return;
    if (shortcut.modifier === 'shift' && !e.shiftKey) return;
    if (shortcut.modifier === 'alt' && !e.altKey) return;

    // Don't require modifier if none specified
    if (!shortcut.modifier && (e.metaKey || e.ctrlKey || e.altKey)) return;

    e.preventDefault();
    shortcut.action();
  }

  setupGlobalControls() {
    // Transport controls (these are in transport.js, but we can reference them here)
    const stopBtn = document.getElementById('stopBtn');
    const fastBtn = document.getElementById('fastBtn');

    stopBtn?.addEventListener('click', () => ws.sendStop());
    fastBtn?.addEventListener('click', () => ws.sendFastModeToggle());

    // Update fast mode button state
    state.subscribe('fastMode', (fastMode) => {
      fastBtn?.classList.toggle('active', fastMode);
      if (fastBtn) {
        fastBtn.textContent = fastMode ? 'Fast Mode ON' : 'Fast Mode';
      }
    });
  }

  togglePlayback() {
    const playing = state.get('playing');
    if (playing) {
      ws.sendStop();
    } else {
      // Can't really "play" without generating - this would need server support
      state.set('status', 'Send a prompt to generate music');
    }
  }

  toggleChat() {
    const chatOpen = state.get('chatOpen');
    state.set('chatOpen', !chatOpen);
  }

  handleEscape() {
    // Close chat if open, or deselect track
    if (state.get('chatOpen')) {
      state.set('chatOpen', false);
    } else if (state.get('selectedTrack')) {
      state.set('selectedTrack', null);
    }
  }

  muteSelectedTrack() {
    const selected = state.get('selectedTrack');
    if (selected) {
      const isMuted = state.isTrackMuted(selected);
      ws.sendTrackMute(selected, !isMuted);
    }
  }

  soloSelectedTrack() {
    const selected = state.get('selectedTrack');
    if (selected) {
      const isSoloed = state.isTrackSoloed(selected);
      ws.sendTrackSolo(selected, !isSoloed);
    }
  }

  deleteSelectedTrack() {
    const selected = state.get('selectedTrack');
    if (selected) {
      if (confirm(`Remove track "${selected}"?`)) {
        ws.sendTrackRemove(selected);
        state.set('selectedTrack', null);
      }
    }
  }

  enterGame() {
    // Only enter game if music is playing
    if (state.get('playing')) {
      game.enter();
    } else {
      state.set('status', 'Generate and play music first to enter game mode');
    }
  }

  // Get formatted shortcut string for display
  getShortcutDisplay(code) {
    const shortcut = this.keyboardShortcuts.get(code);
    if (!shortcut) return '';

    const isMac = navigator.platform.toUpperCase().indexOf('MAC') >= 0;
    let display = '';

    if (shortcut.modifier === 'meta') {
      display += isMac ? '⌘' : 'Ctrl+';
    } else if (shortcut.modifier === 'shift') {
      display += isMac ? '⇧' : 'Shift+';
    } else if (shortcut.modifier === 'alt') {
      display += isMac ? '⌥' : 'Alt+';
    }

    // Convert code to readable key
    const keyName = code.replace('Key', '').replace('Digit', '');
    display += keyName;

    return display;
  }

  // Get all shortcuts for help display
  getAllShortcuts() {
    return Array.from(this.keyboardShortcuts.entries()).map(([code, shortcut]) => ({
      key: this.getShortcutDisplay(code),
      description: shortcut.description,
    }));
  }
}

export const controls = new ControlsManager();
