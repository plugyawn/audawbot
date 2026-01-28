// AUDAWBOT Game - Main game controller
// PS1-era bullet hell where music becomes gameplay

import { state } from '../state.js';
import { renderer } from './renderer.js';
import { player } from './player.js';
import { enemies } from './enemies.js';
import { bullets } from './bullets.js';
import { particles } from './particles.js';
import { audioSync } from './audio-sync.js';
import { transition } from './transition.js';

// Game states
const GameState = {
  IDLE: 'idle',
  ENTERING: 'entering',
  PLAYING: 'playing',
  PAUSED: 'paused',
  GAME_OVER: 'game_over',
  EXITING: 'exiting'
};

class Game {
  constructor() {
    this.canvas = null;
    this.ctx = null;
    this.container = null;

    this.state = GameState.IDLE;
    this.lastTime = 0;
    this.deltaTime = 0;
    this.animationId = null;

    // Game stats
    this.score = 0;
    this.lives = 3;
    this.time = 0;
    this.grazeCount = 0;

    // Input state
    this.keys = {};
    this.mouse = { x: 0, y: 0, down: false };

    // Dimensions
    this.width = 0;
    this.height = 0;
  }

  init() {
    // Create game container
    this.createContainer();

    // Initialize subsystems
    renderer.init(this.canvas, this.ctx);
    player.init(this);
    enemies.init(this);
    bullets.init(this);
    particles.init(this);
    audioSync.init(this);
    transition.init(this);

    // Bind events
    this.bindEvents();

    // Subscribe to state changes
    this.subscribeToState();

    console.log('Game initialized');
  }

  createContainer() {
    // Create overlay container
    this.container = document.createElement('div');
    this.container.id = 'game-container';
    this.container.className = 'game-container';
    this.container.innerHTML = `
      <canvas id="game-canvas"></canvas>
      <div class="game-hud">
        <div class="game-hud-left">
          <div class="game-score">
            <span class="game-label">SCORE</span>
            <span class="game-value" id="game-score">00000000</span>
          </div>
        </div>
        <div class="game-hud-center">
          <div class="game-lives" id="game-lives"></div>
        </div>
        <div class="game-hud-right">
          <div class="game-bpm">
            <span class="game-label">BPM</span>
            <span class="game-value game-bpm-value" id="game-bpm">120</span>
          </div>
        </div>
      </div>
      <div class="game-track-meters" id="game-track-meters"></div>
      <div class="game-overlay game-overlay-hidden" id="game-overlay">
        <div class="game-overlay-content" id="game-overlay-content"></div>
      </div>
    `;

    document.body.appendChild(this.container);

    // Get canvas
    this.canvas = document.getElementById('game-canvas');
    this.ctx = this.canvas.getContext('2d');

    // Initial resize
    this.resize();
  }

  bindEvents() {
    // Keyboard
    window.addEventListener('keydown', (e) => this.onKeyDown(e));
    window.addEventListener('keyup', (e) => this.onKeyUp(e));

    // Mouse
    this.canvas.addEventListener('mousemove', (e) => this.onMouseMove(e));
    this.canvas.addEventListener('mousedown', (e) => this.onMouseDown(e));
    this.canvas.addEventListener('mouseup', (e) => this.onMouseUp(e));

    // Resize
    window.addEventListener('resize', () => this.resize());
  }

  subscribeToState() {
    // Update BPM display
    state.subscribe('bpm', (bpm) => {
      const el = document.getElementById('game-bpm');
      if (el) el.textContent = bpm;
    });

    // Update track meters
    state.subscribe('tracks', (tracks) => {
      this.updateTrackMeters(tracks);
    });
  }

  // Input handlers
  onKeyDown(e) {
    // Ignore if typing in input fields
    if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
      return;
    }

    // Only capture keys when game is active
    if (this.state === GameState.IDLE || this.state === GameState.EXITING) {
      return;
    }

    this.keys[e.code] = true;

    // ESC to exit/pause
    if (e.code === 'Escape') {
      if (this.state === GameState.PLAYING) {
        this.pause();
      } else if (this.state === GameState.PAUSED) {
        this.resume();
      } else if (this.state === GameState.GAME_OVER) {
        this.exit();
      }
    }

    // P to pause
    if (e.code === 'KeyP' && this.state === GameState.PLAYING) {
      this.pause();
    }

    // R to retry
    if (e.code === 'KeyR' && this.state === GameState.GAME_OVER) {
      this.retry();
    }

    // Prevent default for game keys only when game is active
    if (['Space', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'KeyW', 'KeyA', 'KeyS', 'KeyD'].includes(e.code)) {
      e.preventDefault();
    }
  }

  onKeyUp(e) {
    // Ignore if typing in input fields
    if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
      return;
    }

    this.keys[e.code] = false;
  }

  onMouseMove(e) {
    const rect = this.canvas.getBoundingClientRect();
    this.mouse.x = e.clientX - rect.left;
    this.mouse.y = e.clientY - rect.top;
  }

  onMouseDown(e) {
    this.mouse.down = true;
  }

  onMouseUp(e) {
    this.mouse.down = false;
  }

  resize() {
    this.width = window.innerWidth;
    this.height = window.innerHeight;
    this.canvas.width = this.width;
    this.canvas.height = this.height;

    // Update renderer
    if (renderer.resize) {
      renderer.resize(this.width, this.height);
    }
  }

  // Game flow
  async enter() {
    if (this.state !== GameState.IDLE) return;

    this.state = GameState.ENTERING;
    this.container.classList.add('game-active');

    // Reset game state
    this.reset();

    // Play enter transition
    await transition.playEnter();

    // Start game
    this.state = GameState.PLAYING;
    this.lastTime = performance.now();
    this.gameLoop();
  }

  async exit() {
    if (this.state === GameState.IDLE || this.state === GameState.EXITING) return;

    this.state = GameState.EXITING;

    // Cancel game loop
    if (this.animationId) {
      cancelAnimationFrame(this.animationId);
      this.animationId = null;
    }

    // Play exit transition
    await transition.playExit(this.lives > 0);

    // Hide container
    this.container.classList.remove('game-active');

    this.state = GameState.IDLE;
  }

  pause() {
    if (this.state !== GameState.PLAYING) return;

    this.state = GameState.PAUSED;
    this.showOverlay('PAUSED', [
      { label: 'RESUME', action: () => this.resume() },
      { label: 'EXIT', action: () => this.exit() }
    ]);
  }

  resume() {
    if (this.state !== GameState.PAUSED) return;

    this.hideOverlay();
    this.state = GameState.PLAYING;
    this.lastTime = performance.now();
    this.gameLoop();
  }

  gameOver() {
    this.state = GameState.GAME_OVER;

    // Format time
    const minutes = Math.floor(this.time / 60);
    const seconds = Math.floor(this.time % 60);
    const timeStr = `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;

    // Get track count
    const tracks = state.get('tracks') || [];
    const activeTracksCount = tracks.filter(t => !state.isTrackMuted(t.name)).length;

    this.showOverlay('GAME OVER', [
      { label: 'RETRY', action: () => this.retry() },
      { label: 'EXIT TO DAW', action: () => this.exit() }
    ], {
      score: this.score,
      time: timeStr,
      tracks: activeTracksCount
    });
  }

  retry() {
    this.hideOverlay();
    this.reset();
    this.state = GameState.PLAYING;
    this.lastTime = performance.now();
    this.gameLoop();
  }

  reset() {
    this.score = 0;
    this.lives = 3;
    this.time = 0;
    this.grazeCount = 0;
    this.keys = {};

    // Reset subsystems
    player.reset();
    enemies.reset();
    bullets.reset();
    particles.reset();
    audioSync.reset();

    // Update UI
    this.updateScore();
    this.updateLives();
  }

  // Game loop
  gameLoop() {
    if (this.state !== GameState.PLAYING) return;

    try {
      const now = performance.now();
      this.deltaTime = Math.min((now - this.lastTime) / 1000, 0.1); // Cap at 100ms
      this.lastTime = now;

      this.time += this.deltaTime;

      // Update
      this.update(this.deltaTime);

      // Render
      this.render();
    } catch (err) {
      console.error('Game loop error:', err);
    }

    // Continue loop
    this.animationId = requestAnimationFrame(() => this.gameLoop());
  }

  update(dt) {
    // Update audio sync - spawns enemies/bullets based on music
    audioSync.update(dt);

    // Update game objects
    player.update(dt);
    enemies.update(dt);
    bullets.update(dt);
    particles.update(dt);

    // Check collisions
    this.checkCollisions();

    // Update score over time
    const bpm = state.get('bpm') || 120;
    this.score += Math.floor(dt * 10 * (bpm / 120));
    this.updateScore();
  }

  checkCollisions() {
    // Player vs enemy bullets
    const playerBullets = bullets.getPlayerBullets();
    const enemyBullets = bullets.getEnemyBullets();
    const enemyList = enemies.getEnemies();

    // Player hitbox
    const ph = player.getHitbox();

    // Check enemy bullets hitting player
    for (const bullet of enemyBullets) {
      const dist = Math.hypot(bullet.x - ph.x, bullet.y - ph.y);

      // Graze check (near miss)
      if (dist < ph.grazeRadius && !bullet.grazed) {
        bullet.grazed = true;
        this.grazeCount++;
        this.score += 50;
        particles.spawnGraze(bullet.x, bullet.y);
      }

      // Hit check - DISABLED FOR TESTING (player is invincible)
      // if (dist < ph.radius + bullet.radius && !player.isInvincible()) {
      //   this.playerHit();
      //   bullet.dead = true;
      //   break;
      // }
    }

    // Check player bullets hitting enemies
    try {
      for (const bullet of playerBullets) {
        if (!bullet || bullet.dead) continue;
        for (const enemy of enemyList) {
          if (!enemy || enemy.dead) continue;
          const dist = Math.hypot(bullet.x - enemy.x, bullet.y - enemy.y);
          if (dist < (bullet.radius || 5) + (enemy.radius || 15)) {
            bullet.dead = true;
            enemy.hp -= (bullet.damage || 1);

            if (enemy.hp <= 0) {
              enemy.dead = true;
              this.score += (enemy.points || 100);
              particles.spawnExplosion(enemy.x, enemy.y, enemy.color || '#ff4400');
            } else {
              particles.spawnHit(enemy.x, enemy.y);
            }
            break;
          }
        }
      }
    } catch (err) {
      console.error('Collision error:', err);
    }
  }

  playerHit() {
    this.lives--;
    this.updateLives();

    // Spawn death effect
    const pos = player.getPosition();
    particles.spawnPlayerHit(pos.x, pos.y);

    // Screen shake
    renderer.shake(10, 0.3);

    if (this.lives <= 0) {
      // Game over
      particles.spawnExplosion(pos.x, pos.y, '#00ffaa', 50);
      this.gameOver();
    } else {
      // Brief invincibility
      player.setInvincible(2);
    }
  }

  render() {
    renderer.clear();

    // Background layers
    renderer.drawStarfield(this.time);
    renderer.drawGrid(this.time);

    // Game objects
    particles.render(renderer);
    enemies.render(renderer);
    bullets.render(renderer);
    player.render(renderer);

    // Post-processing
    renderer.applyEffects();
  }

  // UI Updates
  updateScore() {
    const el = document.getElementById('game-score');
    if (el) {
      el.textContent = this.score.toString().padStart(8, '0');
    }
  }

  updateLives() {
    const el = document.getElementById('game-lives');
    if (el) {
      el.innerHTML = Array(3).fill(0).map((_, i) =>
        `<span class="game-heart ${i < this.lives ? '' : 'game-heart-empty'}">&#9829;</span>`
      ).join('');
    }
  }

  updateTrackMeters(tracks) {
    const el = document.getElementById('game-track-meters');
    if (!el || !tracks) return;

    el.innerHTML = tracks.map(track => {
      const muted = state.isTrackMuted(track.name);
      const level = muted ? 0 : Math.random() * 0.5 + 0.5; // Simulated level
      return `
        <div class="game-track-meter ${muted ? 'game-track-muted' : ''}">
          <span class="game-track-name">${track.name.toUpperCase()}</span>
          <div class="game-track-bar">
            <div class="game-track-fill" style="width: ${level * 100}%; background: var(--track-${track.type || 'drums'})"></div>
          </div>
        </div>
      `;
    }).join('');
  }

  showOverlay(title, buttons, stats = null) {
    const overlay = document.getElementById('game-overlay');
    const content = document.getElementById('game-overlay-content');

    let html = `<h1 class="game-overlay-title">${title}</h1>`;

    if (stats) {
      html += `
        <div class="game-stats">
          <div class="game-stat"><span>SCORE</span><span>${stats.score.toLocaleString()}</span></div>
          <div class="game-stat"><span>TIME</span><span>${stats.time}</span></div>
          <div class="game-stat"><span>TRACKS</span><span>${stats.tracks}</span></div>
        </div>
      `;
    }

    html += `<div class="game-overlay-buttons">`;
    buttons.forEach(btn => {
      html += `<button class="game-btn" data-action="${btn.label}">${btn.label}</button>`;
    });
    html += `</div>`;

    content.innerHTML = html;

    // Bind button events
    buttons.forEach(btn => {
      const btnEl = content.querySelector(`[data-action="${btn.label}"]`);
      if (btnEl) {
        btnEl.addEventListener('click', btn.action);
      }
    });

    overlay.classList.remove('game-overlay-hidden');
  }

  hideOverlay() {
    const overlay = document.getElementById('game-overlay');
    overlay.classList.add('game-overlay-hidden');
  }

  // Public API
  isPlaying() {
    return this.state === GameState.PLAYING;
  }

  getState() {
    return this.state;
  }

  addScore(points) {
    this.score += points;
    this.updateScore();
  }
}

export const game = new Game();
