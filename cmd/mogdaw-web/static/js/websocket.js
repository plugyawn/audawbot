// MogDAW WebSocket - Connection and message routing

import { state } from './state.js';

class WebSocketManager {
  constructor() {
    this.ws = null;
    this.reconnectAttempts = 0;
    this.maxReconnectAttempts = 5;
    this.reconnectDelay = 1000;
    this.messageHandlers = new Map();
  }

  connect() {
    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const url = `${protocol}//${location.host}/ws`;

    this.ws = new WebSocket(url);

    this.ws.onopen = () => {
      console.log('WebSocket connected');
      state.set('connected', true);
      state.set('status', 'Connected');
      this.reconnectAttempts = 0;
    };

    this.ws.onclose = () => {
      console.log('WebSocket disconnected');
      state.set('connected', false);
      state.set('status', 'Disconnected');
      this.attemptReconnect();
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
      state.set('status', 'Connection error');
    };

    this.ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        this.handleMessage(msg);
      } catch (e) {
        console.error('Failed to parse message:', e);
      }
    };
  }

  attemptReconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      state.set('status', 'Connection failed');
      return;
    }

    this.reconnectAttempts++;
    const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1);

    state.set('status', `Reconnecting in ${delay / 1000}s...`);

    setTimeout(() => {
      this.connect();
    }, delay);
  }

  handleMessage(msg) {
    const { type, payload } = msg;

    switch (type) {
      case 'code':
        this.handleCodeMessage(payload);
        break;

      case 'status':
        state.set('status', payload);
        break;

      case 'error':
        state.addMessage(payload, 'error');
        state.set('status', 'Error');
        break;

      case 'warning':
        state.addMessage(payload, 'warning');
        break;

      case 'stopped':
        state.set('playing', false);
        state.set('status', 'Stopped');
        break;

      case 'fast_mode':
        state.set('fastMode', payload);
        break;

      case 'thinking_start':
        state.set('thinkingMessage', '');
        state.set('status', 'Thinking...');
        break;

      case 'thinking':
        state.update('thinkingMessage', current => (current || '') + payload);
        break;

      case 'stream_start':
        state.set('thinkingMessage', null);
        state.set('streamingMessage', '');
        state.set('status', 'Writing code...');
        break;

      case 'stream':
        state.update('streamingMessage', current => (current || '') + payload);
        break;

      case 'stream_end':
        // Finalize streaming message into chat
        const streamedText = state.get('streamingMessage');
        if (streamedText) {
          state.addMessage(streamedText, 'stream');
        }
        state.set('streamingMessage', null);
        break;

      case 'track_state':
        // Handle track state updates from server
        if (payload.tracks) {
          state.set('tracks', payload.tracks);
        }
        break;

      case 'playhead':
        state.set('position', payload.position);
        break;

      default:
        // Allow custom handlers
        if (this.messageHandlers.has(type)) {
          this.messageHandlers.get(type)(payload);
        } else {
          console.log('Unknown message type:', type);
        }
    }
  }

  handleCodeMessage(payload) {
    const { code, loops, bpm } = payload;

    // Update state
    state.set('currentCode', code);
    state.set('bpm', bpm);
    state.set('playing', true);

    // Convert loops to tracks with additional UI state
    const tracks = loops.map(loop => ({
      name: loop.name,
      samples: loop.samples || [],
      synths: loop.synths || [],
      beats: loop.beats || 4,
      type: this.classifyTrackType(loop),
      muted: state.isTrackMuted(loop.name),
      soloed: state.isTrackSoloed(loop.name),
      volume: state.getTrackVolume(loop.name),
    }));

    state.set('tracks', tracks);
    state.set('status', 'Playing!');
  }

  classifyTrackType(loop) {
    const name = (loop.name || '').toLowerCase();
    const samples = (loop.samples || []).join(' ').toLowerCase();
    const synths = (loop.synths || []).join(' ').toLowerCase();
    const all = `${name} ${samples} ${synths}`;

    if (/drum|kick|snare|hat|bd_|sn_|hat_|beat|perc/.test(all)) return 'drums';
    if (/bass|sub|low/.test(all)) return 'bass';
    if (/synth|lead|saw|square|sine/.test(all)) return 'synth';
    if (/chord|pad|keys|piano/.test(all)) return 'chords';
    if (/fx|effect|noise|ambient|vinyl/.test(all)) return 'fx';
    if (/sample|loop_/.test(all)) return 'sample';

    return 'synth'; // Default
  }

  // Register custom message handler
  on(type, handler) {
    this.messageHandlers.set(type, handler);
  }

  // Send methods
  send(type, payload = null) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ type, payload }));
    } else {
      console.warn('WebSocket not connected');
    }
  }

  sendGenerate(prompt) {
    state.addMessage(prompt, 'user');
    this.send('generate', { prompt });
    state.set('status', 'Generating...');
  }

  sendStop() {
    this.send('stop');
  }

  sendPlay() {
    this.send('play');
    state.set('status', 'Replaying...');
  }

  sendFastModeToggle() {
    this.send('fast_mode');
  }

  sendTrackMute(trackName, muted) {
    state.setTrackMuted(trackName, muted);
    this.send('track_mute', { track: trackName, muted });
  }

  sendTrackSolo(trackName, soloed) {
    state.setTrackSoloed(trackName, soloed);
    this.send('track_solo', { track: trackName, soloed });
  }

  sendTrackVolume(trackName, volume) {
    state.setTrackVolume(trackName, volume);
    this.send('track_volume', { track: trackName, volume });
  }

  sendTrackRemove(trackName) {
    this.send('track_remove', { track: trackName });
  }

  sendBPMChange(bpm) {
    state.set('bpm', bpm);
    this.send('bpm_change', { bpm });
  }

  disconnect() {
    if (this.ws) {
      this.ws.close();
    }
  }
}

// Export singleton
export const ws = new WebSocketManager();
