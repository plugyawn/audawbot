// Audio synchronization - Beat-driven version
// Everything syncs to the BPM - bullets, effects, visuals

import { state } from '../state.js';
import { bullets } from './bullets.js';
import { enemies } from './enemies.js';
import { particles } from './particles.js';
import { renderer } from './renderer.js';

class AudioSync {
  constructor() {
    this.game = null;
    this.time = 0;
    this.lastTime = 0;
    this.lastBeat = -1;

    // Music state
    this.intensity = 0.5;
    this.trackCount = 0;
    this.bpm = 120;
    this.beatDuration = 0.5;
  }

  init(game) {
    this.game = game;
    this.reset();

    // Subscribe to tracks to get intensity
    state.subscribe('tracks', (tracks) => {
      if (tracks && tracks.length > 0) {
        const active = tracks.filter(t => !state.isTrackMuted(t.name));
        this.trackCount = active.length;
        this.intensity = Math.min(1, 0.3 + active.length * 0.15);
      } else {
        this.trackCount = 0;
        this.intensity = 0.5;
      }
    });
  }

  reset() {
    this.time = 0;
    this.lastTime = 0;
    this.lastBeat = -1;
  }

  update(dt) {
    if (!this.game || !this.game.isPlaying()) return;

    this.time += dt;

    const width = this.game.width;
    const height = this.game.height;
    this.bpm = state.get('bpm') || 120;
    this.beatDuration = 60 / this.bpm;

    // Calculate beat info
    const currentBeat = Math.floor(this.time / this.beatDuration);
    const beatPhase = (this.time % this.beatDuration) / this.beatDuration;

    // Pulse peaks at beat start (phase 0)
    const pulse = Math.pow(1 - beatPhase, 2); // Sharp attack, smooth decay

    // 16th note subdivision for hi-hat feel
    const sixteenthPhase = (this.time % (this.beatDuration / 4)) / (this.beatDuration / 4);
    const sixteenthPulse = Math.pow(1 - sixteenthPhase, 3);

    // Update renderer with beat info
    renderer.setMusicState({
      intensity: this.intensity,
      pulse: pulse,
      sixteenthPulse: sixteenthPulse,
      bpm: this.bpm,
      beat: currentBeat,
      beatPhase: beatPhase,
      hasLowEnd: this.trackCount > 1,
      time: this.time,
    });

    // Spawn glitter particles that pulse with beat
    this.spawnBeatGlitter(width, height, pulse, sixteenthPulse);

    // Grace period - 8 beats before danger starts
    const gracePeriodBeats = 8;
    if (currentBeat < gracePeriodBeats) {
      this.lastBeat = currentBeat;
      this.lastTime = this.time;
      return;
    }

    // On each new beat
    if (currentBeat !== this.lastBeat) {
      this.onBeat(currentBeat, width, height);
    }

    this.lastBeat = currentBeat;
    this.lastTime = this.time;
  }

  onBeat(beatNum, width, height) {
    try {
      const beatInBar = beatNum % 4;
      const barNum = Math.floor(beatNum / 4);

      // Kick on beats 0, 2 - spawn bullet ring
      if (beatInBar === 0 || beatInBar === 2) {
        this.spawnKickBullets(width, height);
        renderer.pulse(0.3);
        renderer.shake(2 + this.intensity * 3, 0.1);
      }

      // Snare on beats 1, 3 - spawn burst
      if (beatInBar === 1 || beatInBar === 3) {
        this.spawnSnareBullets(width, height);
        renderer.pulse(0.2);
      }

      // Every beat - spawn some ambient bullets
      this.spawnBeatBullets(width, height, beatInBar);

      // Every 4 bars, spawn an enemy
      if (beatInBar === 0 && barNum % 2 === 0 && beatNum > 8) {
        this.spawnEnemy(width, height);
      }

      // Visual beat flash
      particles.spawnBeatPulse(
        width / 2 + (Math.random() - 0.5) * width * 0.3,
        50 + Math.random() * 100,
        beatInBar === 0 ? '#ff4444' : beatInBar === 2 ? '#ff6644' : '#ffaa44',
        20 + this.intensity * 15
      );
    } catch (err) {
      console.error('onBeat error:', err);
    }
  }

  spawnBeatGlitter(width, height, pulse, sixteenthPulse) {
    // Glitter intensity based on beat
    const glitterCount = Math.floor(pulse * 3 + sixteenthPulse * 2);

    for (let i = 0; i < glitterCount; i++) {
      const x = Math.random() * width;
      const y = Math.random() * height * 0.3; // Top third

      // Colors that shift with time
      const hue = (this.time * 50 + Math.random() * 60) % 360;
      const color = `hsl(${hue}, 80%, 70%)`;

      particles.spawn({
        x,
        y,
        vx: (Math.random() - 0.5) * 20,
        vy: 10 + Math.random() * 30,
        size: 1 + pulse * 3,
        color,
        life: 0.5 + Math.random() * 0.5,
        gravity: 0,
        friction: 1,
      });
    }

    // Spawn edge sparkles on strong beats
    if (pulse > 0.8) {
      for (let i = 0; i < 3; i++) {
        const side = Math.random() > 0.5;
        particles.spawn({
          x: side ? 0 : width,
          y: Math.random() * height * 0.5,
          vx: side ? 50 + Math.random() * 50 : -50 - Math.random() * 50,
          vy: Math.random() * 30,
          size: 2 + Math.random() * 3,
          color: '#ffffff',
          life: 0.8,
          friction: 2,
        });
      }
    }
  }

  spawnBeatBullets(width, height, beatInBar) {
    // Spawn a small wave of bullets on every beat
    const count = 2 + Math.floor(this.intensity * 2);
    const spawnX = width * 0.2 + Math.random() * width * 0.6;
    const spawnY = 20 + Math.random() * 60;

    for (let i = 0; i < count; i++) {
      const spread = 0.4 + beatInBar * 0.1; // More spread on off-beats
      const angle = Math.PI / 2 + (Math.random() - 0.5) * spread;
      const speed = 60 + this.bpm * 0.5 + Math.random() * 40; // Speed tied to BPM

      bullets.spawnEnemyBullet(
        spawnX + (Math.random() - 0.5) * 80,
        spawnY,
        Math.cos(angle) * speed,
        Math.sin(angle) * speed,
        3 + Math.random() * 2,
        `hsl(${beatInBar * 30 + 340}, 80%, 60%)`
      );
    }
  }

  spawnKickBullets(width, height) {
    // Big circular burst from center-top
    const cx = width / 2 + (Math.random() - 0.5) * width * 0.3;
    const cy = 40;
    const count = 6 + Math.floor(this.intensity * 4);
    const speed = 50 + this.bpm * 0.6;

    for (let i = 0; i < count; i++) {
      const angle = (i / count) * Math.PI * 2;
      bullets.spawnEnemyBullet(
        cx, cy,
        Math.cos(angle) * speed,
        Math.sin(angle) * speed * 0.5 + speed * 0.5, // Bias downward
        5,
        '#ff4444'
      );
    }
  }

  spawnSnareBullets(width, height) {
    // Scattered burst from random position
    const cx = width * 0.2 + Math.random() * width * 0.6;
    const cy = 60 + Math.random() * 40;
    const count = 4 + Math.floor(this.intensity * 3);
    const speed = 40 + this.bpm * 0.5;

    for (let i = 0; i < count; i++) {
      const angle = Math.PI / 2 + (Math.random() - 0.5) * 1.2;
      bullets.spawnEnemyBullet(
        cx + (Math.random() - 0.5) * 60,
        cy,
        Math.cos(angle) * speed,
        Math.sin(angle) * speed,
        4,
        '#ffaa44'
      );
    }
  }

  spawnEnemy(width, height) {
    const x = width * 0.1 + Math.random() * width * 0.8;
    const types = ['chaser', 'waveShooter', 'crystal', 'glitcher'];
    const type = types[Math.floor(Math.random() * types.length)];

    switch(type) {
      case 'chaser':
        enemies.spawnChaser(x, -30);
        break;
      case 'waveShooter':
        enemies.spawnWaveShooter(x, -30);
        break;
      case 'crystal':
        enemies.spawnCrystal(x, -30);
        break;
      default:
        enemies.spawnGlitcher(x, -30);
    }
  }
}

export const audioSync = new AudioSync();
