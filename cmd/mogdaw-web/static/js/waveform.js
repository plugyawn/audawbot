// MogDAW Waveform - Procedural waveform generation

export class WaveformGenerator {
  constructor(canvas) {
    this.canvas = canvas;
    this.ctx = canvas.getContext('2d');
    this.dpr = window.devicePixelRatio || 1;
  }

  resize() {
    const rect = this.canvas.getBoundingClientRect();
    this.canvas.width = rect.width * this.dpr;
    this.canvas.height = rect.height * this.dpr;
    this.ctx.scale(this.dpr, this.dpr);
    this.width = rect.width;
    this.height = rect.height;
  }

  // Generate waveform based on track type and metadata
  generate(track, color) {
    this.resize();
    this.ctx.clearRect(0, 0, this.width, this.height);

    const type = track.type || 'synth';
    const beats = track.beats || 4;
    const samples = track.samples || [];
    const synths = track.synths || [];
    const muted = track.muted;

    // Set color with transparency for muted
    this.ctx.fillStyle = muted ? this.adjustAlpha(color, 0.3) : color;
    this.ctx.strokeStyle = muted ? this.adjustAlpha(color, 0.5) : color;

    switch (type) {
      case 'drums':
        this.drawDrumWaveform(beats, samples);
        break;
      case 'bass':
        this.drawBassWaveform(beats);
        break;
      case 'synth':
      case 'chords':
        this.drawSynthWaveform(beats, synths);
        break;
      case 'fx':
        this.drawFXWaveform(beats);
        break;
      case 'sample':
        this.drawSampleWaveform(beats);
        break;
      default:
        this.drawSynthWaveform(beats, synths);
    }
  }

  // Drum waveform - spiky transients like real audio
  drawDrumWaveform(beats, samples) {
    const hasKick = samples.some(s => /bd_|kick|bass/.test(s));
    const hasSnare = samples.some(s => /sn_|snare/.test(s));
    const hasHat = samples.some(s => /hat_|cymbal/.test(s));

    const centerY = this.height / 2;
    const samplesPerPixel = 3; // More samples = spikier
    const totalSamples = this.width * samplesPerPixel;

    // Generate sample data
    const samples_data = new Float32Array(totalSamples);

    for (let i = 0; i < totalSamples; i++) {
      const progress = i / totalSamples;
      const beatProgress = progress * beats;
      const currentBeat = Math.floor(beatProgress);
      const beatPhase = beatProgress - currentBeat;

      let amplitude = 0;

      // Kick - sharp attack, quick decay
      if (hasKick && (currentBeat % 2 === 0)) {
        const kickEnv = this.sharpTransient(beatPhase, 0.01, 0.08);
        amplitude += kickEnv * 0.9;
      }

      // Snare - sharp with noise tail
      if (hasSnare && (currentBeat % 2 === 1)) {
        const snareEnv = this.sharpTransient(beatPhase, 0.005, 0.1);
        const noiseTail = Math.exp(-beatPhase * 8) * (Math.random() - 0.5) * 0.4;
        amplitude += snareEnv * 0.7 + noiseTail;
      }

      // Hi-hat - very sharp, multiple per beat
      if (hasHat) {
        const hatPhase = (beatPhase * 4) % 1;
        const hatEnv = this.sharpTransient(hatPhase, 0.002, 0.04);
        amplitude += hatEnv * 0.35;
      }

      // Add micro-variation for realistic texture
      amplitude += (Math.random() - 0.5) * 0.08 * amplitude;

      samples_data[i] = amplitude * (Math.random() > 0.5 ? 1 : -1);
    }

    this.drawWaveformBars(samples_data, centerY, 0.45);
  }

  // Sharp transient envelope for realistic drums
  sharpTransient(phase, attack, decay) {
    if (phase > decay * 4) return 0;
    const attackVal = Math.min(1, phase / attack);
    const releaseVal = Math.exp(-phase / decay);
    return attackVal * releaseVal;
  }

  // Draw waveform as vertical bars with reflective effect (glassmorphic DAW look)
  drawWaveformBars(samples, centerY, heightScale) {
    const barWidth = Math.max(1, this.width / samples.length);
    const maxHeight = this.height * heightScale;

    // Get the current color before any drawing
    const mainColor = this.ctx.fillStyle;

    // Draw main waveform bars first
    this.ctx.save();
    this.ctx.fillStyle = mainColor;
    this.ctx.shadowColor = mainColor;
    this.ctx.shadowBlur = 6;
    this.ctx.globalAlpha = 0.9;

    for (let i = 0; i < samples.length; i++) {
      const x = (i / samples.length) * this.width;
      const amplitude = Math.abs(samples[i]);
      const barHeight = amplitude * maxHeight;

      if (barHeight > 0.5) {
        // Draw symmetric bar from center
        this.ctx.fillRect(x, centerY - barHeight, barWidth, barHeight * 2);
      }
    }
    this.ctx.restore();

    // Draw reflection underneath (fading down)
    this.ctx.save();
    this.ctx.globalAlpha = 0.2;

    for (let i = 0; i < samples.length; i += 2) { // Every other for performance
      const x = (i / samples.length) * this.width;
      const amplitude = Math.abs(samples[i]);
      const barHeight = amplitude * maxHeight;

      if (barHeight > 1) {
        // Reflection gradient fading down
        const reflectGradient = this.ctx.createLinearGradient(
          x, centerY + barHeight * 0.3,
          x, centerY + barHeight * 1.2
        );
        reflectGradient.addColorStop(0, mainColor);
        reflectGradient.addColorStop(1, 'transparent');

        this.ctx.fillStyle = reflectGradient;
        this.ctx.fillRect(x, centerY + barHeight * 0.3, barWidth * 2, barHeight * 0.8);
      }
    }
    this.ctx.restore();

    // Draw highlight on top portion of bars
    this.ctx.save();
    this.ctx.globalAlpha = 0.25;
    this.ctx.globalCompositeOperation = 'lighter';

    for (let i = 0; i < samples.length; i += 3) { // Every third for performance
      const x = (i / samples.length) * this.width;
      const amplitude = Math.abs(samples[i]);
      const barHeight = amplitude * maxHeight;

      if (barHeight > 1) {
        // Highlight gradient on top
        const highlightGradient = this.ctx.createLinearGradient(x, centerY - barHeight, x, centerY - barHeight * 0.3);
        highlightGradient.addColorStop(0, 'rgba(255,255,255,0.5)');
        highlightGradient.addColorStop(1, 'rgba(255,255,255,0)');

        this.ctx.fillStyle = highlightGradient;
        this.ctx.fillRect(x, centerY - barHeight, barWidth * 3, barHeight * 0.7);
      }
    }
    this.ctx.restore();
  }

  // Bass waveform - chunky low-frequency bars
  drawBassWaveform(beats) {
    const centerY = this.height / 2;
    const samplesPerPixel = 4;
    const totalSamples = this.width * samplesPerPixel;
    const baseFreq = beats * 2;

    const samples = new Float32Array(totalSamples);

    for (let i = 0; i < totalSamples; i++) {
      const progress = i / totalSamples;

      // Fundamental + harmonics for rich bass
      let y = Math.sin(progress * baseFreq * Math.PI * 2);
      y += Math.sin(progress * baseFreq * Math.PI * 4) * 0.4;
      y += Math.sin(progress * baseFreq * Math.PI * 6) * 0.15;
      y += Math.sin(progress * baseFreq * Math.PI * 8) * 0.08;

      // Per-beat envelope
      const beatPhase = (progress * beats) % 1;
      const envelope = 0.6 + 0.4 * Math.exp(-beatPhase * 4);
      y *= envelope;

      // Add subtle grit
      y += (Math.random() - 0.5) * 0.1 * Math.abs(y);

      samples[i] = y;
    }

    this.drawWaveformBars(samples, centerY, 0.4);
  }

  // Synth waveform - detailed harmonic-rich bars
  drawSynthWaveform(beats, synths) {
    const centerY = this.height / 2;
    const samplesPerPixel = 4;
    const totalSamples = this.width * samplesPerPixel;

    const isSaw = synths.some(s => /saw|supersaw|blade/.test(s));
    const isSquare = synths.some(s => /square|pulse/.test(s));

    const samples = new Float32Array(totalSamples);
    const baseFreq = beats * 4;

    for (let i = 0; i < totalSamples; i++) {
      const progress = i / totalSamples;
      let y = 0;

      if (isSaw) {
        // Rich sawtooth harmonics
        for (let h = 1; h <= 12; h++) {
          y += Math.sin(progress * baseFreq * Math.PI * 2 * h) / h;
        }
        y *= 0.6;
      } else if (isSquare) {
        // Square wave harmonics (odd only)
        for (let h = 1; h <= 11; h += 2) {
          y += Math.sin(progress * baseFreq * Math.PI * 2 * h) / h;
        }
        y *= 0.7;
      } else {
        // Pad with detuned oscillators
        y = Math.sin(progress * baseFreq * Math.PI * 2);
        y += Math.sin(progress * baseFreq * 1.007 * Math.PI * 2) * 0.5;
        y += Math.sin(progress * baseFreq * 0.993 * Math.PI * 2) * 0.5;
        y += Math.sin(progress * baseFreq * 2 * Math.PI * 2) * 0.25;
        y += Math.sin(progress * baseFreq * 3 * Math.PI * 2) * 0.1;
      }

      // Amplitude modulation
      const mod = 0.7 + 0.3 * Math.sin(progress * beats * Math.PI);
      y *= mod;

      // High-frequency texture
      y += (Math.random() - 0.5) * 0.06;

      samples[i] = y;
    }

    this.drawWaveformBars(samples, centerY, 0.38);
  }

  // FX waveform - noisy ambient texture
  drawFXWaveform(beats) {
    const centerY = this.height / 2;
    const samplesPerPixel = 5;
    const totalSamples = this.width * samplesPerPixel;

    const samples = new Float32Array(totalSamples);
    const seed = beats * 1000;

    for (let i = 0; i < totalSamples; i++) {
      const progress = i / totalSamples;

      // Multiple octaves of pseudo-noise
      let y = 0;
      y += Math.sin(progress * 7 + seed) * 0.5;
      y += Math.sin(progress * 13 + seed * 0.7) * 0.3;
      y += Math.sin(progress * 29 + seed * 0.3) * 0.2;
      y += Math.sin(progress * 53 + seed * 0.5) * 0.15;
      y += Math.sin(progress * 97 + seed * 0.2) * 0.1;

      // High-frequency noise detail
      y += (Math.random() - 0.5) * 0.3;

      // Fade edges
      const edgeFade = Math.sin(progress * Math.PI);
      y *= edgeFade * 0.8 + 0.2;

      samples[i] = y;
    }

    this.drawWaveformBars(samples, centerY, 0.35);
  }

  // Sample waveform - realistic audio-like with high detail
  drawSampleWaveform(beats) {
    const centerY = this.height / 2;
    const samplesPerPixel = 6; // High detail
    const totalSamples = this.width * samplesPerPixel;

    const samples = new Float32Array(totalSamples);
    const seed = beats * 1000;

    for (let i = 0; i < totalSamples; i++) {
      const progress = i / totalSamples;

      // Rich harmonic content
      let y = 0;
      y += Math.sin(progress * 31 + seed) * 0.4;
      y += Math.sin(progress * 67 + seed * 0.7) * 0.3;
      y += Math.sin(progress * 127 + seed * 0.3) * 0.2;
      y += Math.sin(progress * 199 + seed * 0.5) * 0.15;
      y += Math.sin(progress * 311 + seed * 0.9) * 0.1;
      y += Math.sin(progress * 479 + seed * 0.4) * 0.08;

      // Amplitude envelope
      const attack = Math.min(1, progress * 15);
      const release = Math.min(1, (1 - progress) * 4);
      const envelope = attack * release;
      y *= envelope;

      // Random variation for realistic texture
      y += (Math.random() - 0.5) * 0.15;

      samples[i] = y;
    }

    this.drawWaveformBars(samples, centerY, 0.42);
  }

  // Helper to adjust alpha of a color
  adjustAlpha(color, alpha) {
    if (color.startsWith('#')) {
      const r = parseInt(color.slice(1, 3), 16);
      const g = parseInt(color.slice(3, 5), 16);
      const b = parseInt(color.slice(5, 7), 16);
      return `rgba(${r}, ${g}, ${b}, ${alpha})`;
    }
    if (color.startsWith('rgb')) {
      return color.replace(/rgba?\(/, 'rgba(').replace(/\)$/, `, ${alpha})`);
    }
    return color;
  }

  // Clear canvas
  clear() {
    this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
  }
}

// Get track color from CSS variable
export function getTrackColor(type) {
  const colors = {
    drums: getComputedStyle(document.documentElement).getPropertyValue('--track-drums').trim() || '#e74c3c',
    bass: getComputedStyle(document.documentElement).getPropertyValue('--track-bass').trim() || '#9b59b6',
    synth: getComputedStyle(document.documentElement).getPropertyValue('--track-synth').trim() || '#27ae60',
    chords: getComputedStyle(document.documentElement).getPropertyValue('--track-chords').trim() || '#3498db',
    fx: getComputedStyle(document.documentElement).getPropertyValue('--track-fx').trim() || '#f39c12',
    sample: getComputedStyle(document.documentElement).getPropertyValue('--track-sample').trim() || '#e91e63',
  };

  return colors[type] || colors.synth;
}
