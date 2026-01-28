// Enemy types and spawning

import { state } from '../state.js';
import { player } from './player.js';
import { bullets } from './bullets.js';

class Enemies {
  constructor() {
    this.game = null;
    this.enemies = [];

    // Enemy definitions
    this.types = {
      // Synth enemies - green chasers
      chaser: {
        color: '#44ff88',
        radius: 15,
        hp: 3,
        points: 100,
        speed: 150,
        behavior: 'chase'
      },
      // Bass enemies - purple wave shooters
      waveShooter: {
        color: '#aa44ff',
        radius: 20,
        hp: 5,
        points: 200,
        speed: 80,
        behavior: 'wave'
      },
      // Chord enemies - blue crystals
      crystal: {
        color: '#4488ff',
        radius: 18,
        hp: 4,
        points: 150,
        speed: 100,
        behavior: 'orbit'
      },
      // FX enemies - orange glitchers
      glitcher: {
        color: '#ff8844',
        radius: 12,
        hp: 2,
        points: 75,
        speed: 200,
        behavior: 'erratic'
      }
    };
  }

  init(game) {
    this.game = game;
    this.enemies = [];
  }

  reset() {
    this.enemies = [];
  }

  update(dt) {
    const playerPos = player.getPosition();

    for (const enemy of this.enemies) {
      // Update based on behavior
      switch (enemy.behavior) {
        case 'chase':
          this.updateChaser(enemy, playerPos, dt);
          break;
        case 'wave':
          this.updateWaveShooter(enemy, playerPos, dt);
          break;
        case 'orbit':
          this.updateOrbit(enemy, dt);
          break;
        case 'erratic':
          this.updateErratic(enemy, dt);
          break;
        case 'straight':
          this.updateStraight(enemy, dt);
          break;
        default:
          this.updateStraight(enemy, dt);
      }

      // Update rotation
      enemy.rotation += enemy.rotationSpeed * dt;

      // Update shoot timer
      if (enemy.shootTimer !== undefined) {
        enemy.shootTimer -= dt;
        if (enemy.shootTimer <= 0) {
          this.enemyShoot(enemy, playerPos);
          enemy.shootTimer = enemy.shootRate;
        }
      }
    }

    // Remove dead or off-screen enemies
    this.enemies = this.enemies.filter(e =>
      !e.dead &&
      e.x > -50 && e.x < this.game.width + 50 &&
      e.y > -50 && e.y < this.game.height + 100
    );
  }

  updateChaser(enemy, playerPos, dt) {
    // Move toward player
    const dx = playerPos.x - enemy.x;
    const dy = playerPos.y - enemy.y;
    const dist = Math.hypot(dx, dy);

    if (dist > 0) {
      enemy.x += (dx / dist) * enemy.speed * dt;
      enemy.y += (dy / dist) * enemy.speed * dt;
    }
  }

  updateWaveShooter(enemy, playerPos, dt) {
    // Move down slowly, oscillate horizontally
    enemy.y += enemy.speed * dt * 0.5;
    enemy.x += Math.sin(enemy.time * 2) * enemy.speed * dt;
    enemy.time += dt;
  }

  updateOrbit(enemy, dt) {
    // Move in a circular pattern
    enemy.orbitAngle += enemy.speed * dt * 0.02;
    const targetX = enemy.orbitCenterX + Math.cos(enemy.orbitAngle) * enemy.orbitRadius;
    const targetY = enemy.orbitCenterY + Math.sin(enemy.orbitAngle) * enemy.orbitRadius + dt * 30;

    enemy.x += (targetX - enemy.x) * 0.1;
    enemy.y += (targetY - enemy.y) * 0.1;
    enemy.orbitCenterY += dt * 30; // Slowly drift down
  }

  updateErratic(enemy, dt) {
    // Random direction changes
    enemy.erraticTimer -= dt;
    if (enemy.erraticTimer <= 0) {
      enemy.erraticVx = (Math.random() - 0.5) * enemy.speed * 2;
      enemy.erraticVy = Math.random() * enemy.speed * 0.5 + enemy.speed * 0.3;
      enemy.erraticTimer = 0.3 + Math.random() * 0.5;
    }

    enemy.x += enemy.erraticVx * dt;
    enemy.y += enemy.erraticVy * dt;

    // Keep on screen horizontally
    if (enemy.x < 50) enemy.erraticVx = Math.abs(enemy.erraticVx);
    if (enemy.x > this.game.width - 50) enemy.erraticVx = -Math.abs(enemy.erraticVx);
  }

  updateStraight(enemy, dt) {
    enemy.x += enemy.vx * dt;
    enemy.y += enemy.vy * dt;
  }

  enemyShoot(enemy, playerPos) {
    const dx = playerPos.x - enemy.x;
    const dy = playerPos.y - enemy.y;
    const dist = Math.hypot(dx, dy);

    if (dist > 0) {
      const bulletSpeed = 200;
      const vx = (dx / dist) * bulletSpeed;
      const vy = (dy / dist) * bulletSpeed;

      bullets.spawnEnemyBullet(
        enemy.x, enemy.y,
        vx, vy,
        6, enemy.color
      );
    }
  }

  // Spawn methods called by audio-sync
  spawnChaser(x, y) {
    const type = this.types.chaser;
    this.enemies.push({
      ...type,
      x,
      y,
      type: 'chaser',
      maxHp: type.hp,
      rotation: 0,
      rotationSpeed: 2,
      shootTimer: 1,
      shootRate: 1.5
    });
  }

  spawnWaveShooter(x, y) {
    const type = this.types.waveShooter;
    this.enemies.push({
      ...type,
      x,
      y,
      type: 'spiral',
      maxHp: type.hp,
      rotation: 0,
      rotationSpeed: 1,
      time: Math.random() * Math.PI * 2,
      shootTimer: 0.5,
      shootRate: 0.8
    });
  }

  spawnCrystal(x, y) {
    const type = this.types.crystal;
    this.enemies.push({
      ...type,
      x,
      y,
      type: 'crystal',
      maxHp: type.hp,
      rotation: 0,
      rotationSpeed: 3,
      orbitAngle: Math.random() * Math.PI * 2,
      orbitRadius: 50 + Math.random() * 50,
      orbitCenterX: x,
      orbitCenterY: y,
      shootTimer: 0.8,
      shootRate: 1.2
    });
  }

  spawnGlitcher(x, y) {
    const type = this.types.glitcher;
    this.enemies.push({
      ...type,
      x,
      y,
      type: 'glitcher',
      maxHp: type.hp,
      rotation: 0,
      rotationSpeed: 5,
      erraticTimer: 0,
      erraticVx: 0,
      erraticVy: type.speed
    });
  }

  spawnStraight(x, y, vx, vy, type = 'chaser') {
    const typeDef = this.types[type] || this.types.chaser;
    this.enemies.push({
      ...typeDef,
      x,
      y,
      vx,
      vy,
      type,
      maxHp: typeDef.hp,
      rotation: Math.atan2(vy, vx),
      rotationSpeed: 0,
      behavior: 'straight'
    });
  }

  getEnemies() {
    return this.enemies;
  }

  render(renderer) {
    for (const enemy of this.enemies) {
      renderer.drawEnemy(enemy);
    }
  }
}

export const enemies = new Enemies();
