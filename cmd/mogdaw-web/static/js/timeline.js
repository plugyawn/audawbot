// MogDAW Timeline - Track rendering and management

import { state } from './state.js';
import { ws } from './websocket.js';
import { WaveformGenerator, getTrackColor } from './waveform.js';

class TimelineManager {
  constructor() {
    this.container = null;
    this.tracksContainer = null;
    this.waveformGenerators = new Map();
    this.playheadPosition = 0;
    this.animationFrame = null;
  }

  init(containerSelector) {
    this.container = document.querySelector(containerSelector);
    if (!this.container) {
      console.error('Timeline container not found');
      return;
    }

    this.createStructure();
    this.subscribeToState();
    this.startPlayheadAnimation();
  }

  createStructure() {
    this.container.innerHTML = `
      <div class="timeline-header">
        <h2 class="text-xs text-secondary uppercase tracking-wide">Timeline</h2>
        <div class="timeline-controls flex gap-2">
          <span class="text-xs text-muted" id="trackCount">0 tracks</span>
        </div>
      </div>
      <div class="timeline-tracks glass-scroll" id="timelineTracks"></div>
    `;

    this.tracksContainer = document.getElementById('timelineTracks');
    this.trackCount = document.getElementById('trackCount');
  }

  subscribeToState() {
    state.subscribe('tracks', (tracks) => this.renderTracks(tracks));
  }

  renderTracks(tracks) {
    if (!this.tracksContainer) return;

    if (!tracks || tracks.length === 0) {
      this.tracksContainer.innerHTML = `
        <div class="timeline-empty">
          <svg class="timeline-empty-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
            <path d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zm12-3c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2z"/>
          </svg>
          <h3>No tracks yet</h3>
          <p>Type a prompt to generate music</p>
        </div>
      `;
      this.trackCount.textContent = '0 tracks';
      return;
    }

    this.trackCount.textContent = `${tracks.length} track${tracks.length !== 1 ? 's' : ''}`;

    this.tracksContainer.innerHTML = tracks.map((track, index) => {
      const isMuted = state.isTrackMuted(track.name);
      const isSoloed = state.isTrackSoloed(track.name);
      const volume = state.getTrackVolume(track.name);
      const trackType = track.type || 'synth';

      const info = [
        ...(track.samples || []).slice(0, 2),
        ...(track.synths || []).slice(0, 1)
      ].join(', ') || 'empty';

      return `
        <div class="track ${trackType} ${isMuted ? 'muted' : ''}"
             data-track="${track.name}" data-index="${index}">
          <div class="track-header">
            <div class="track-color ${trackType}"></div>
            <div class="track-info">
              <div class="track-name" title="${track.name}">${track.name}</div>
              <div class="track-type">${info}</div>
            </div>
            <div class="track-controls">
              <div class="track-volume">
                <input type="range" class="slider track-volume-slider"
                       min="0" max="1" step="0.01" value="${volume}"
                       data-action="volume" title="Volume">
              </div>
              <div class="track-meter stereo-meter">
                <div class="level-meter">
                  <div class="level-meter-fill" style="height: ${Math.random() * 60 + 20}%"></div>
                </div>
                <div class="level-meter">
                  <div class="level-meter-fill" style="height: ${Math.random() * 60 + 20}%"></div>
                </div>
              </div>
              <button class="track-btn track-delete btn-ghost" data-action="delete" title="Remove track">
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M18 6L6 18M6 6l12 12"/>
                </svg>
              </button>
            </div>
          </div>
          <div class="track-waveform">
            <canvas class="waveform-canvas" id="waveform-${index}"></canvas>
            <div class="beat-grid">${this.renderBeatGrid(track.beats)}</div>
            <div class="playhead" id="playhead-${index}"></div>
          </div>
        </div>
      `;
    }).join('');

    // Bind events
    this.bindTrackEvents();

    // Generate waveforms
    this.generateWaveforms(tracks);
  }

  renderBeatGrid(beats) {
    const numBeats = Math.max(4, Math.ceil(beats || 4));
    let html = '';
    for (let i = 0; i < numBeats; i++) {
      const isDownbeat = i % 4 === 0;
      html += `<div class="beat-line ${isDownbeat ? 'downbeat' : ''}"></div>`;
    }
    return html;
  }

  bindTrackEvents() {
    // Use event delegation
    this.tracksContainer.addEventListener('click', (e) => {
      const btn = e.target.closest('[data-action]');
      if (!btn) return;

      const track = btn.closest('.track');
      const trackName = track?.dataset.track;
      if (!trackName) return;

      const action = btn.dataset.action;

      switch (action) {
        case 'delete':
          if (confirm(`Remove track "${trackName}"?`)) {
            ws.sendTrackRemove(trackName);
          }
          break;
      }
    });

    // Volume sliders
    this.tracksContainer.addEventListener('input', (e) => {
      if (e.target.dataset.action === 'volume') {
        const track = e.target.closest('.track');
        const trackName = track?.dataset.track;
        if (trackName) {
          ws.sendTrackVolume(trackName, parseFloat(e.target.value));
        }
      }
    });
  }

  generateWaveforms(tracks) {
    tracks.forEach((track, index) => {
      const canvas = document.getElementById(`waveform-${index}`);
      if (!canvas) return;

      const generator = new WaveformGenerator(canvas);
      const color = getTrackColor(track.type);
      generator.generate(track, color);

      this.waveformGenerators.set(track.name, { generator, track, color });
    });
  }

  regenerateWaveform(trackName) {
    const cached = this.waveformGenerators.get(trackName);
    if (cached) {
      const isMuted = state.isTrackMuted(trackName);
      const track = { ...cached.track, muted: isMuted };
      cached.generator.generate(track, cached.color);
    }
  }

  startPlayheadAnimation() {
    this.playbackStartTime = performance.now();
    this.playbackStartBeat = state.get('position') || 0;

    const animate = () => {
      if (state.get('playing')) {
        const bpm = state.get('bpm') || 120;
        const beatDuration = 60000 / bpm; // ms per beat
        const totalBeats = 4; // Assuming 4-beat loops

        const elapsed = performance.now() - this.playbackStartTime;
        const beatsElapsed = elapsed / beatDuration;
        const currentBeat = this.playbackStartBeat + beatsElapsed;

        // Update state position (for game audio sync)
        state.set('position', currentBeat);

        // Update playhead visual
        this.playheadPosition = (currentBeat % totalBeats) / totalBeats * 100;

        // Update all playheads
        const playheads = this.tracksContainer?.querySelectorAll('.playhead');
        playheads?.forEach(ph => {
          ph.style.left = `${this.playheadPosition}%`;
        });

        // Update level meters with random values (simulated)
        const meters = this.tracksContainer?.querySelectorAll('.level-meter-fill');
        meters?.forEach(meter => {
          const height = Math.random() * 40 + 30;
          meter.style.height = `${height}%`;
        });
      }

      this.animationFrame = requestAnimationFrame(animate);
    };

    animate();
  }

  stopPlayheadAnimation() {
    if (this.animationFrame) {
      cancelAnimationFrame(this.animationFrame);
    }
  }

  destroy() {
    this.stopPlayheadAnimation();
    this.waveformGenerators.clear();
  }
}

export const timeline = new TimelineManager();
