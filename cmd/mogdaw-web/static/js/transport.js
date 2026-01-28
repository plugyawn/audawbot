// MogDAW Transport - Play/Stop/BPM controls

import { state } from './state.js';
import { ws } from './websocket.js';
import { game } from './game/index.js';

class TransportManager {
  constructor() {
    this.container = null;
    this.metronomeInterval = null;
    this.currentBeat = 0;
  }

  init(containerSelector) {
    this.container = document.querySelector(containerSelector);
    if (!this.container) return;

    this.render();
    this.bindEvents();
    this.subscribeToState();
  }

  render() {
    this.container.innerHTML = `
      <div class="transport-logo">
        <div class="logo">au<span class="logo-daw">daw</span>bot</div>
      </div>

      <div class="transport-controls">
        <button class="transport-btn" id="rewindBtn" title="Rewind">
          <svg viewBox="0 0 24 24" fill="currentColor">
            <path d="M11 18V6l-8.5 6 8.5 6zm.5-6l8.5 6V6l-8.5 6z"/>
          </svg>
        </button>
        <button class="transport-btn transport-btn-play" id="playBtn" title="Play">
          <svg viewBox="0 0 24 24" fill="currentColor">
            <path d="M8 5v14l11-7z"/>
          </svg>
        </button>
        <button class="transport-btn transport-btn-stop" id="stopBtn" title="Stop">
          <svg viewBox="0 0 24 24" fill="currentColor">
            <path d="M6 6h12v12H6z"/>
          </svg>
        </button>
        <button class="transport-btn transport-btn-record" id="recordBtn" title="Record">
          <svg viewBox="0 0 24 24" fill="currentColor">
            <circle cx="12" cy="12" r="8"/>
          </svg>
        </button>
      </div>

      <div class="transport-divider"></div>

      <div class="transport-bpm">
        <div class="bpm-value" id="bpmValue" title="Click to edit BPM">120</div>
        <div class="bpm-label">BPM</div>
      </div>

      <div class="transport-divider"></div>

      <div class="transport-time">
        <span class="time-value" id="timeValue">00:00:00</span>
        <span class="time-ms" id="timeMs">.000</span>
      </div>

      <div class="transport-position">
        <span class="position-bar" id="positionBar">1</span>
        <span class="position-beat" id="positionBeat">.1</span>
        <span class="position-tick" id="positionTick">.00</span>
      </div>

      <div class="transport-divider"></div>

      <div class="transport-metronome">
        <button class="metronome-btn" id="metronomeBtn" title="Metronome">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M12 2L8 22h8L12 2z"/>
            <path d="M8 12h8"/>
          </svg>
        </button>
        <div class="metronome-indicator" id="metronomeIndicator">
          <div class="beat-dot downbeat"></div>
          <div class="beat-dot"></div>
          <div class="beat-dot"></div>
          <div class="beat-dot"></div>
        </div>
      </div>

      <div class="transport-divider"></div>

      <div class="transport-modes">
        <button class="mode-btn" id="fastBtn" title="Fast Mode - Skip thinking">Fast</button>
        <button class="mode-btn" id="loopBtn" title="Loop Mode">Loop</button>
      </div>

      <div class="transport-divider"></div>

      <button class="game-enter-btn" id="gameEnterBtn" title="Enter the music - Bullet hell mode!">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M12 2L8 8h8L12 2z"/>
          <path d="M8 8v10l4 4 4-4V8"/>
          <circle cx="12" cy="14" r="2" fill="currentColor"/>
        </svg>
        ENTER
      </button>
    `;
  }

  bindEvents() {
    // Play button - play/pause toggle
    document.getElementById('playBtn')?.addEventListener('click', () => {
      const playing = state.get('playing');
      const currentCode = state.get('currentCode');

      if (playing) {
        // Currently playing - stop it
        ws.sendStop();
      } else if (currentCode) {
        // Not playing but we have code - replay it
        ws.sendPlay();
      } else {
        // No code yet - prompt user
        state.set('status', 'Generate music first with a prompt');
      }
    });

    // Stop button
    document.getElementById('stopBtn')?.addEventListener('click', () => {
      ws.sendStop();
    });

    // Record button
    document.getElementById('recordBtn')?.addEventListener('click', () => {
      const recording = state.get('recording');
      state.set('recording', !recording);
    });

    // Rewind button
    document.getElementById('rewindBtn')?.addEventListener('click', () => {
      state.set('position', 0);
    });

    // Fast mode toggle
    document.getElementById('fastBtn')?.addEventListener('click', () => {
      ws.sendFastModeToggle();
    });

    // Loop mode toggle
    document.getElementById('loopBtn')?.addEventListener('click', () => {
      const loopBtn = document.getElementById('loopBtn');
      loopBtn?.classList.toggle('active');
    });

    // Metronome toggle
    document.getElementById('metronomeBtn')?.addEventListener('click', () => {
      this.toggleMetronome();
    });

    // BPM click to edit
    document.getElementById('bpmValue')?.addEventListener('click', () => {
      this.editBPM();
    });

    // Game enter button
    document.getElementById('gameEnterBtn')?.addEventListener('click', () => {
      if (state.get('playing')) {
        game.enter();
      }
    });
  }

  subscribeToState() {
    // BPM updates
    state.subscribe('bpm', (bpm) => {
      const bpmValue = document.getElementById('bpmValue');
      if (bpmValue) {
        bpmValue.textContent = bpm;
      }
    });

    // Playing state
    state.subscribe('playing', (playing) => {
      const playBtn = document.getElementById('playBtn');
      playBtn?.classList.toggle('playing', playing);

      // Update play button icon
      if (playBtn) {
        playBtn.innerHTML = playing
          ? `<svg viewBox="0 0 24 24" fill="currentColor"><path d="M6 4h4v16H6zM14 4h4v16h-4z"/></svg>`
          : `<svg viewBox="0 0 24 24" fill="currentColor"><path d="M8 5v14l11-7z"/></svg>`;
      }

      // Show/hide game enter button
      const gameEnterBtn = document.getElementById('gameEnterBtn');
      gameEnterBtn?.classList.toggle('visible', playing);

      // Start/stop time counter
      if (playing) {
        this.startTimeCounter();
      } else {
        this.stopTimeCounter();
      }
    });

    // Recording state
    state.subscribe('recording', (recording) => {
      const recordBtn = document.getElementById('recordBtn');
      recordBtn?.classList.toggle('recording', recording);
    });

    // Fast mode
    state.subscribe('fastMode', (fastMode) => {
      const fastBtn = document.getElementById('fastBtn');
      fastBtn?.classList.toggle('active', fastMode);
    });

    // Position updates
    state.subscribe('position', (position) => {
      this.updatePosition(position);
    });
  }

  startTimeCounter() {
    this.startTime = Date.now();
    this.timeInterval = setInterval(() => {
      const elapsed = Date.now() - this.startTime;
      this.updateTimeDisplay(elapsed);
    }, 50);
  }

  stopTimeCounter() {
    if (this.timeInterval) {
      clearInterval(this.timeInterval);
      this.timeInterval = null;
    }
  }

  updateTimeDisplay(ms) {
    const seconds = Math.floor(ms / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);

    const timeValue = document.getElementById('timeValue');
    const timeMs = document.getElementById('timeMs');

    if (timeValue) {
      timeValue.textContent = [
        String(hours).padStart(2, '0'),
        String(minutes % 60).padStart(2, '0'),
        String(seconds % 60).padStart(2, '0'),
      ].join(':');
    }

    if (timeMs) {
      timeMs.textContent = `.${String(ms % 1000).padStart(3, '0')}`;
    }
  }

  updatePosition(beats) {
    const bpm = state.get('bpm') || 120;
    const beatsPerBar = 4;

    const bar = Math.floor(beats / beatsPerBar) + 1;
    const beat = Math.floor(beats % beatsPerBar) + 1;
    const tick = Math.round((beats % 1) * 100);

    document.getElementById('positionBar').textContent = bar;
    document.getElementById('positionBeat').textContent = `.${beat}`;
    document.getElementById('positionTick').textContent = `.${String(tick).padStart(2, '0')}`;

    // Update metronome beat indicator
    this.updateMetronomeIndicator(beat);
  }

  toggleMetronome() {
    const metronomeBtn = document.getElementById('metronomeBtn');
    const isActive = metronomeBtn?.classList.toggle('active');

    if (isActive) {
      this.startMetronome();
    } else {
      this.stopMetronome();
    }
  }

  startMetronome() {
    const bpm = state.get('bpm') || 120;
    const interval = 60000 / bpm;

    this.currentBeat = 0;
    this.metronomeInterval = setInterval(() => {
      this.currentBeat = (this.currentBeat % 4) + 1;
      this.updateMetronomeIndicator(this.currentBeat);
      // Could play click sound here if we had audio context
    }, interval);
  }

  stopMetronome() {
    if (this.metronomeInterval) {
      clearInterval(this.metronomeInterval);
      this.metronomeInterval = null;
    }
    this.updateMetronomeIndicator(0);
  }

  updateMetronomeIndicator(beat) {
    const dots = document.querySelectorAll('#metronomeIndicator .beat-dot');
    dots.forEach((dot, index) => {
      dot.classList.toggle('active', index + 1 === beat);
    });
  }

  editBPM() {
    const currentBPM = state.get('bpm') || 120;
    const newBPM = prompt('Enter BPM (20-300):', currentBPM);

    if (newBPM !== null) {
      const bpm = parseInt(newBPM, 10);
      if (!isNaN(bpm) && bpm >= 20 && bpm <= 300) {
        ws.sendBPMChange(bpm);
      } else {
        alert('Please enter a valid BPM between 20 and 300');
      }
    }
  }

  destroy() {
    this.stopTimeCounter();
    this.stopMetronome();
  }
}

export const transport = new TransportManager();
