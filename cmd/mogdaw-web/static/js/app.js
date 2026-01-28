// MogDAW App - Main entry point

import { state } from './state.js';
import { ws } from './websocket.js';
import { timeline } from './timeline.js';
import { chat } from './chat.js';
import { effects } from './effects.js';
import { transport } from './transport.js';
import { controls } from './controls.js';
import { game } from './game/index.js';

class MogDAWApp {
  constructor() {
    this.initialized = false;
    this.darkMode = false;
  }

  init() {
    if (this.initialized) return;

    console.log('Initializing MogDAW...');

    // Initialize WebSocket connection
    ws.connect();

    // Initialize UI components
    transport.init('.transport');
    timeline.init('.timeline-container');
    effects.init('.effects-panel');
    chat.init();
    controls.init();

    // Initialize game module
    game.init();

    // Setup game sidebar button
    document.getElementById('gameBtn')?.addEventListener('click', () => {
      if (state.get('playing')) {
        game.enter();
      } else {
        state.set('status', 'Generate and play music first to enter game mode');
      }
    });

    // Setup theme toggle
    this.initTheme();

    // Focus chat input on load
    setTimeout(() => {
      document.getElementById('chatPrompt')?.focus();
    }, 100);

    this.initialized = true;
    console.log('MogDAW initialized');
  }

  initTheme() {
    // Check for saved preference or system preference
    const savedTheme = localStorage.getItem('mogdaw-theme');
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;

    if (savedTheme === 'dark' || (!savedTheme && prefersDark)) {
      this.setDarkMode(true);
    }

    // Bind toggle button
    document.getElementById('themeToggle')?.addEventListener('click', () => {
      this.toggleTheme();
    });

    // Listen for system preference changes
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
      if (!localStorage.getItem('mogdaw-theme')) {
        this.setDarkMode(e.matches);
      }
    });
  }

  toggleTheme() {
    this.setDarkMode(!this.darkMode);
    localStorage.setItem('mogdaw-theme', this.darkMode ? 'dark' : 'light');
  }

  setDarkMode(dark) {
    this.darkMode = dark;
    document.documentElement.setAttribute('data-theme', dark ? 'dark' : 'light');

    // Update icon
    const icon = document.getElementById('themeIcon');
    if (icon) {
      icon.innerHTML = dark
        ? '<path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>'
        : '<circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/>';
    }
  }

  // Public API
  getState() {
    return state;
  }

  send(type, payload) {
    ws.send(type, payload);
  }

  generateMusic(prompt) {
    ws.sendGenerate(prompt);
  }

  stop() {
    ws.sendStop();
  }

  // Game API
  enterGame() {
    game.enter();
  }

  exitGame() {
    game.exit();
  }
}

// Create and export app instance
export const app = new MogDAWApp();

// Initialize on DOM ready
if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', () => app.init());
} else {
  app.init();
}

// Expose to window for debugging
window.MogDAW = app;
