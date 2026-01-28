// MogDAW State Management - Reactive state for the application

class State {
  constructor() {
    this.listeners = new Map();
    this.state = {
      // Connection
      connected: false,

      // Playback
      playing: false,
      recording: false,
      bpm: 120,
      position: 0, // In beats

      // Mode
      fastMode: false,

      // Tracks
      tracks: [],
      selectedTrack: null,
      soloedTracks: new Set(),
      mutedTracks: new Set(),
      trackVolumes: new Map(),

      // Code
      currentCode: '',

      // Chat
      chatOpen: true,
      chatMinimized: false,
      chatPosition: { x: null, y: null }, // null = default position
      messages: [],

      // Effects
      effectsExpanded: false,
      effects: {
        freq: 0.5,
        res: 0.3,
        delay: 0.0,
        reverb: 0.2,
      },
      selectedPreset: 'default',

      // UI
      status: 'Ready',
      streamingMessage: null,
      thinkingMessage: null,

      // Game
      gameActive: false,
      gameScore: 0,
      gameHighScore: parseInt(localStorage.getItem('mogdaw-highscore') || '0', 10),
    };
  }

  // Get current state value
  get(key) {
    return this.state[key];
  }

  // Set state value and notify listeners
  set(key, value) {
    const oldValue = this.state[key];
    this.state[key] = value;
    this.notify(key, value, oldValue);
  }

  // Update nested state
  update(key, updater) {
    const oldValue = this.state[key];
    const newValue = updater(oldValue);
    this.state[key] = newValue;
    this.notify(key, newValue, oldValue);
  }

  // Subscribe to state changes
  subscribe(key, callback) {
    if (!this.listeners.has(key)) {
      this.listeners.set(key, new Set());
    }
    this.listeners.get(key).add(callback);

    // Return unsubscribe function
    return () => {
      this.listeners.get(key).delete(callback);
    };
  }

  // Notify all listeners for a key
  notify(key, newValue, oldValue) {
    if (this.listeners.has(key)) {
      this.listeners.get(key).forEach(callback => {
        callback(newValue, oldValue);
      });
    }
  }

  // Batch multiple updates
  batch(updates) {
    const changes = [];
    for (const [key, value] of Object.entries(updates)) {
      const oldValue = this.state[key];
      this.state[key] = value;
      changes.push({ key, newValue: value, oldValue });
    }
    // Notify after all updates
    changes.forEach(({ key, newValue, oldValue }) => {
      this.notify(key, newValue, oldValue);
    });
  }

  // Track-specific helpers
  isTrackMuted(trackName) {
    return this.state.mutedTracks.has(trackName);
  }

  isTrackSoloed(trackName) {
    return this.state.soloedTracks.has(trackName);
  }

  getTrackVolume(trackName) {
    return this.state.trackVolumes.get(trackName) ?? 1.0;
  }

  setTrackMuted(trackName, muted) {
    const mutedTracks = new Set(this.state.mutedTracks);
    if (muted) {
      mutedTracks.add(trackName);
    } else {
      mutedTracks.delete(trackName);
    }
    this.set('mutedTracks', mutedTracks);
  }

  setTrackSoloed(trackName, soloed) {
    const soloedTracks = new Set(this.state.soloedTracks);
    if (soloed) {
      soloedTracks.add(trackName);
    } else {
      soloedTracks.delete(trackName);
    }
    this.set('soloedTracks', soloedTracks);
  }

  setTrackVolume(trackName, volume) {
    const trackVolumes = new Map(this.state.trackVolumes);
    trackVolumes.set(trackName, volume);
    this.set('trackVolumes', trackVolumes);
  }

  // Add a chat message
  addMessage(text, type = 'system') {
    const message = {
      id: Date.now(),
      text,
      type,
      timestamp: new Date(),
    };
    this.update('messages', messages => [...messages, message]);
    return message;
  }

  // Get effective track audibility (considering solo)
  isTrackAudible(trackName) {
    const hasSoloedTracks = this.state.soloedTracks.size > 0;
    const isSoloed = this.state.soloedTracks.has(trackName);
    const isMuted = this.state.mutedTracks.has(trackName);

    if (isMuted) return false;
    if (hasSoloedTracks && !isSoloed) return false;
    return true;
  }

  // Reset state
  reset() {
    this.state.tracks = [];
    this.state.currentCode = '';
    this.state.messages = [];
    this.state.mutedTracks = new Set();
    this.state.soloedTracks = new Set();
    this.state.trackVolumes = new Map();
    this.notify('tracks', [], this.state.tracks);
    this.notify('messages', [], this.state.messages);
  }
}

// Export singleton instance
export const state = new State();
