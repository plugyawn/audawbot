// Player ship controller

import { state } from '../state.js';
import { bullets } from './bullets.js';

class Player {
  constructor() {
    this.game = null;

    // Position and movement
    this.x = 0;
    this.y = 0;
    this.vx = 0;
    this.vy = 0;
    this.speed = 400;
    this.focusSpeed = 200; // Slower when focused
    this.friction = 0.85;

    // Ship properties
    this.size = 20;
    this.rotation = 0;
    this.color = '#00ffaa';

    // Hitbox (small center point for bullet hell)
    this.hitboxRadius = 4;
    this.grazeRadius = 20;

    // Shooting
    this.fireRate = 0.1; // seconds between shots
    this.fireTimer = 0;
    this.autoFire = true;

    // State
    this.invincible = false;
    this.invincibleTime = 0;
    this.engineGlow = 1;
  }

  init(game) {
    this.game = game;
    this.reset();
  }

  reset() {
    this.x = this.game.width / 2;
    this.y = this.game.height * 0.75;
    this.vx = 0;
    this.vy = 0;
    this.fireTimer = 0;
    // Start with invincibility so player doesn't die immediately
    this.setInvincible(3);
  }

  update(dt) {
    const keys = this.game.keys;
    const mouse = this.game.mouse;

    // Determine if focused (slow mode)
    const focused = keys['ShiftLeft'] || keys['ShiftRight'];
    const currentSpeed = focused ? this.focusSpeed : this.speed;

    // Keyboard movement
    let inputX = 0;
    let inputY = 0;

    if (keys['KeyW'] || keys['ArrowUp']) inputY -= 1;
    if (keys['KeyS'] || keys['ArrowDown']) inputY += 1;
    if (keys['KeyA'] || keys['ArrowLeft']) inputX -= 1;
    if (keys['KeyD'] || keys['ArrowRight']) inputX += 1;

    // Normalize diagonal movement
    if (inputX !== 0 && inputY !== 0) {
      inputX *= 0.707;
      inputY *= 0.707;
    }

    // Apply acceleration
    this.vx += inputX * currentSpeed * dt * 10;
    this.vy += inputY * currentSpeed * dt * 10;

    // Apply friction
    this.vx *= this.friction;
    this.vy *= this.friction;

    // Clamp velocity
    const maxVel = currentSpeed;
    const vel = Math.hypot(this.vx, this.vy);
    if (vel > maxVel) {
      this.vx = (this.vx / vel) * maxVel;
      this.vy = (this.vy / vel) * maxVel;
    }

    // Update position
    this.x += this.vx * dt;
    this.y += this.vy * dt;

    // Boundary constraints (keep on screen)
    const margin = this.size;
    this.x = Math.max(margin, Math.min(this.game.width - margin, this.x));
    this.y = Math.max(margin, Math.min(this.game.height - margin, this.y));

    // Engine glow based on movement
    const moving = Math.abs(inputX) > 0 || Math.abs(inputY) > 0;
    this.engineGlow = moving ? Math.min(this.engineGlow + dt * 5, 1.5) : Math.max(this.engineGlow - dt * 3, 0.5);

    // Shooting
    this.fireTimer -= dt;
    const shooting = this.autoFire || keys['Space'] || mouse.down;

    if (shooting && this.fireTimer <= 0) {
      this.shoot();
      this.fireTimer = this.fireRate;
    }

    // Update invincibility
    if (this.invincible) {
      this.invincibleTime -= dt;
      if (this.invincibleTime <= 0) {
        this.invincible = false;
      }
    }

    // Update rotation based on velocity (slight tilt)
    this.rotation = this.vx * 0.002;
  }

  shoot() {
    // Get BPM for shot pattern variation
    const bpm = state.get('bpm') || 120;

    // Main shot
    bullets.spawnPlayerBullet(this.x, this.y - this.size, 0, -800, 5, '#00ffaa');

    // Side shots at higher BPM
    if (bpm >= 140) {
      bullets.spawnPlayerBullet(this.x - 10, this.y - this.size + 5, -50, -750, 4, '#00cc88');
      bullets.spawnPlayerBullet(this.x + 10, this.y - this.size + 5, 50, -750, 4, '#00cc88');
    }

    // Extra shots at very high BPM
    if (bpm >= 170) {
      bullets.spawnPlayerBullet(this.x - 20, this.y - this.size + 10, -100, -700, 3, '#00aa66');
      bullets.spawnPlayerBullet(this.x + 20, this.y - this.size + 10, 100, -700, 3, '#00aa66');
    }
  }

  setInvincible(duration) {
    this.invincible = true;
    this.invincibleTime = duration;
  }

  render(renderer) {
    // Blink when invincible (only if time remaining)
    if (this.invincible && this.invincibleTime > 0 && Math.floor(this.invincibleTime * 10) % 2 === 0) {
      return;
    }

    // Draw ship
    renderer.drawShip(this.x, this.y, this.size, this.rotation, this.color, this.engineGlow);

    // Draw hitbox indicator when focused
    if (this.game.keys['ShiftLeft'] || this.game.keys['ShiftRight']) {
      renderer.drawCircle(this.x, this.y, this.hitboxRadius, '#ffffff', false);
    }
  }

  getHitbox() {
    return {
      x: this.x,
      y: this.y,
      radius: this.hitboxRadius,
      grazeRadius: this.grazeRadius
    };
  }

  getPosition() {
    return { x: this.x, y: this.y };
  }

  isInvincible() {
    return this.invincible;
  }
}

export const player = new Player();
