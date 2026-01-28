// audawbot Chat - Retro-Futuristic AI Interface

import { state } from './state.js';
import { ws } from './websocket.js';

// Flavour text for cycling display during thinking
const FLAVOUR_TEXTS = [
  'Analyzing harmonic structure',
  'Computing beat patterns',
  'Synthesizing melodies',
  'Calibrating frequencies',
  'Processing audio matrix',
  'Optimizing waveforms',
  'Generating sonic textures',
  'Mapping rhythm topology',
  'Decoding musical DNA',
  'Assembling sound particles',
  'Quantizing temporal flow',
  'Rendering audio space',
  'Initializing synth cores',
  'Modulating signal paths',
  'Constructing soundscape'
];

class ChatManager {
  constructor() {
    this.container = null;
    this.messagesContainer = null;
    this.promptInput = null;
    this.statusDisplay = null;

    // Thinking state
    this.isThinking = false;
    this.thinkingElement = null;
    this.flavourIndex = 0;
    this.flavourInterval = null;
    this.thinkingBuffer = [];
    this.scrollInterval = null;
  }

  init() {
    this.container = document.getElementById('chatPanel');
    this.messagesContainer = document.getElementById('chatMessages');
    this.promptInput = document.getElementById('chatPrompt');
    this.statusDisplay = document.getElementById('statusDisplay');

    if (!this.container) {
      console.error('Chat panel not found');
      return;
    }

    this.bindEvents();
    this.subscribeToState();
    this.showIdleState();
  }

  bindEvents() {
    // Send message
    document.getElementById('chatSend')?.addEventListener('click', () => this.sendMessage());
    this.promptInput?.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        this.sendMessage();
      }
    });

    // Clear button
    document.getElementById('clearBtn')?.addEventListener('click', () => this.clearAll());
  }

  sendMessage() {
    const text = this.promptInput.value.trim();
    if (!text) return;

    ws.sendGenerate(text);
    this.promptInput.value = '';
    this.promptInput.focus();
  }

  clearAll() {
    // Clear any thinking state
    this.stopThinking();

    // Clear tracks via state
    state.set('tracks', []);
    state.set('messages', []);
    state.set('currentCode', '');
    state.set('status', 'Ready');

    // Show idle state
    this.showIdleState();
  }

  showIdleState() {
    if (!this.messagesContainer) return;

    this.messagesContainer.innerHTML = `
      <div class="idle-display">
        <div class="idle-orb"></div>
        <div class="idle-text">Awaiting input</div>
      </div>
    `;
  }

  showThinkingState() {
    if (!this.messagesContainer || this.isThinking) return;

    this.isThinking = true;
    this.thinkingBuffer = [];

    this.messagesContainer.innerHTML = `
      <div class="thinking-active">
        <div class="thinking-header">
          <div class="thinking-indicator">
            <div class="thinking-dot"></div>
            <div class="thinking-dot"></div>
            <div class="thinking-dot"></div>
          </div>
          <span class="thinking-label">Processing</span>
        </div>
        <div class="flavour-display">
          <span class="flavour-text">${FLAVOUR_TEXTS[0]}</span>
        </div>
        <div class="thinking-scroll">
          <div class="thinking-text"></div>
        </div>
      </div>
    `;

    this.thinkingElement = this.messagesContainer.querySelector('.thinking-text');
    this.startFlavourCycle();
  }

  startFlavourCycle() {
    const flavourEl = this.messagesContainer?.querySelector('.flavour-text');
    if (!flavourEl) return;

    this.flavourIndex = 0;

    this.flavourInterval = setInterval(() => {
      this.flavourIndex = (this.flavourIndex + 1) % FLAVOUR_TEXTS.length;

      // Fade out, change, fade in
      flavourEl.style.opacity = '0';
      flavourEl.style.transform = 'translateY(-5px)';

      setTimeout(() => {
        flavourEl.textContent = FLAVOUR_TEXTS[this.flavourIndex];
        flavourEl.style.opacity = '1';
        flavourEl.style.transform = 'translateY(0)';
      }, 200);

    }, 2500);
  }

  stopFlavourCycle() {
    if (this.flavourInterval) {
      clearInterval(this.flavourInterval);
      this.flavourInterval = null;
    }
  }

  updateThinkingText(text) {
    if (!this.thinkingElement) return;

    // Add to buffer, keep last N characters for smooth display
    this.thinkingBuffer.push(text);

    // Get last portion of thinking text - show more context
    const fullText = this.thinkingBuffer.join('');
    const maxChars = 300;
    const displayText = fullText.length > maxChars
      ? '...' + fullText.slice(-maxChars)
      : fullText;

    // Update with smooth transition
    this.thinkingElement.style.transition = 'opacity 0.3s ease';
    this.thinkingElement.textContent = displayText;
  }

  stopThinking() {
    this.isThinking = false;
    this.stopFlavourCycle();
    this.thinkingBuffer = [];

    if (this.scrollInterval) {
      clearInterval(this.scrollInterval);
      this.scrollInterval = null;
    }
  }

  showCompletionState(message) {
    this.stopThinking();

    if (!this.messagesContainer) return;

    // Brief completion animation then back to idle
    this.messagesContainer.innerHTML = `
      <div class="idle-display">
        <div class="idle-orb" style="animation: completePulse 0.5s ease-out;"></div>
        <div class="idle-text" style="color: var(--accent);">${this.escapeHtml(message)}</div>
      </div>
    `;

    // Return to idle after delay
    setTimeout(() => {
      if (!this.isThinking) {
        this.showIdleState();
      }
    }, 3000);
  }

  escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
  }

  subscribeToState() {
    // Connection status - update sidebar indicator only
    state.subscribe('connected', (connected) => {
      const statusDot = document.getElementById('connectionStatus');
      statusDot?.classList.toggle('disconnected', !connected);
    });

    // Status text
    state.subscribe('status', (status) => {
      if (this.statusDisplay) {
        this.statusDisplay.textContent = status;
      }

      // Check for completion states - these indicate generation is done
      const isComplete = status && (
        status.includes('Generated') ||
        status.includes('Complete') ||
        status.includes('Playing')
      );

      if (isComplete) {
        this.showCompletionState(status);
      }
    });

    // Streaming message - this is the actual output, we can show briefly
    state.subscribe('streamingMessage', (text) => {
      if (text === null) {
        // Stream ended
        return;
      }
      // We're not showing streaming output anymore, just status
    });

    // Thinking message - the main display now
    state.subscribe('thinkingMessage', (text) => {
      if (text === null) {
        // Thinking ended - return to idle if we were thinking
        if (this.isThinking) {
          this.stopThinking();
          this.showIdleState();
        }
        return;
      }

      // Start thinking display if not already
      if (!this.isThinking) {
        this.showThinkingState();
      }

      // Update the thinking text display
      this.updateThinkingText(text);
    });

    // Track updates - show brief notification
    state.subscribe('tracks', (tracks) => {
      if (tracks && tracks.length > 0 && !this.isThinking) {
        // Could show track count update
      }
    });
  }
}

export const chat = new ChatManager();
