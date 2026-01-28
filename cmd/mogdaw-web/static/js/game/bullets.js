// Bullet pool and patterns

class Bullets {
  constructor() {
    this.game = null;
    this.playerBullets = [];
    this.enemyBullets = [];

    // Pool limits
    this.maxPlayerBullets = 100;
    this.maxEnemyBullets = 500;
  }

  init(game) {
    this.game = game;
  }

  reset() {
    this.playerBullets = [];
    this.enemyBullets = [];
  }

  update(dt) {
    // Update player bullets
    for (const bullet of this.playerBullets) {
      bullet.x += bullet.vx * dt;
      bullet.y += bullet.vy * dt;

      // Mark off-screen as dead
      if (bullet.y < -20 || bullet.y > this.game.height + 20 ||
          bullet.x < -20 || bullet.x > this.game.width + 20) {
        bullet.dead = true;
      }
    }

    // Update enemy bullets
    for (const bullet of this.enemyBullets) {
      bullet.x += bullet.vx * dt;
      bullet.y += bullet.vy * dt;

      // Apply acceleration if any
      if (bullet.ax) bullet.vx += bullet.ax * dt;
      if (bullet.ay) bullet.vy += bullet.ay * dt;

      // Apply angular velocity for spiral patterns
      if (bullet.angularVel) {
        const speed = Math.hypot(bullet.vx, bullet.vy);
        const angle = Math.atan2(bullet.vy, bullet.vx) + bullet.angularVel * dt;
        bullet.vx = Math.cos(angle) * speed;
        bullet.vy = Math.sin(angle) * speed;
      }

      // Mark off-screen as dead
      if (bullet.y < -50 || bullet.y > this.game.height + 50 ||
          bullet.x < -50 || bullet.x > this.game.width + 50) {
        bullet.dead = true;
      }
    }

    // Remove dead bullets
    this.playerBullets = this.playerBullets.filter(b => !b.dead);
    this.enemyBullets = this.enemyBullets.filter(b => !b.dead);
  }

  // Spawn methods
  spawnPlayerBullet(x, y, vx, vy, radius, color) {
    if (this.playerBullets.length >= this.maxPlayerBullets) return;

    this.playerBullets.push({
      x, y, vx, vy, radius, color,
      damage: 1,
      dead: false
    });
  }

  spawnEnemyBullet(x, y, vx, vy, radius, color, options = {}) {
    if (this.enemyBullets.length >= this.maxEnemyBullets) return;

    this.enemyBullets.push({
      x, y, vx, vy, radius, color,
      ax: options.ax || 0,
      ay: options.ay || 0,
      angularVel: options.angularVel || 0,
      grazed: false,
      dead: false
    });
  }

  // Pattern spawners (called by audio-sync)
  spawnKickRing(x, y, count, speed, color = '#ff4444') {
    for (let i = 0; i < count; i++) {
      const angle = (i / count) * Math.PI * 2;
      const vx = Math.cos(angle) * speed;
      const vy = Math.sin(angle) * speed;
      this.spawnEnemyBullet(x, y, vx, vy, 6, color);
    }
  }

  spawnSnareBurst(x, y, rings, bulletsPerRing, speed, color = '#ffaa44') {
    for (let r = 0; r < rings; r++) {
      const ringSpeed = speed * (1 + r * 0.3);
      const offset = r * 0.1; // Slight rotation offset per ring

      setTimeout(() => {
        for (let i = 0; i < bulletsPerRing; i++) {
          const angle = (i / bulletsPerRing) * Math.PI * 2 + offset;
          const vx = Math.cos(angle) * ringSpeed;
          const vy = Math.sin(angle) * ringSpeed;
          this.spawnEnemyBullet(x, y, vx, vy, 5, color);
        }
      }, r * 50);
    }
  }

  spawnHihatSwarm(x, y, count, spread, speed, color = '#ffff44') {
    const playerPos = this.game ? { x: this.game.width / 2, y: this.game.height * 0.75 } : { x, y: y + 200 };

    for (let i = 0; i < count; i++) {
      const baseAngle = Math.atan2(playerPos.y - y, playerPos.x - x);
      const angle = baseAngle + (Math.random() - 0.5) * spread;
      const bulletSpeed = speed * (0.8 + Math.random() * 0.4);

      const vx = Math.cos(angle) * bulletSpeed;
      const vy = Math.sin(angle) * bulletSpeed;

      this.spawnEnemyBullet(x, y, vx, vy, 3, color);
    }
  }

  spawnBassWave(y, direction, speed, color = '#aa44ff') {
    const segments = 20;
    const amplitude = 30;
    const waveLength = this.game ? this.game.width / 2 : 400;

    for (let i = 0; i < segments; i++) {
      const x = direction > 0 ? -10 : (this.game ? this.game.width + 10 : 800);
      const yOffset = Math.sin((i / segments) * Math.PI * 4) * amplitude;

      this.spawnEnemyBullet(
        x,
        y + yOffset + (i - segments / 2) * 20,
        direction * speed,
        0,
        8,
        color
      );
    }
  }

  spawnSpiral(x, y, arms, bulletsPerArm, speed, spin, color = '#44ff88') {
    for (let arm = 0; arm < arms; arm++) {
      const armAngle = (arm / arms) * Math.PI * 2;

      for (let i = 0; i < bulletsPerArm; i++) {
        const delay = i * 100;

        setTimeout(() => {
          const angle = armAngle + (i * 0.2);
          const vx = Math.cos(angle) * speed;
          const vy = Math.sin(angle) * speed;

          this.spawnEnemyBullet(x, y, vx, vy, 5, color, {
            angularVel: spin
          });
        }, delay);
      }
    }
  }

  spawnAimedBullet(x, y, targetX, targetY, speed, radius, color) {
    const dx = targetX - x;
    const dy = targetY - y;
    const dist = Math.hypot(dx, dy);

    if (dist > 0) {
      const vx = (dx / dist) * speed;
      const vy = (dy / dist) * speed;
      this.spawnEnemyBullet(x, y, vx, vy, radius, color);
    }
  }

  spawnRadialBurst(x, y, count, speed, color, angleOffset = 0) {
    for (let i = 0; i < count; i++) {
      const angle = (i / count) * Math.PI * 2 + angleOffset;
      const vx = Math.cos(angle) * speed;
      const vy = Math.sin(angle) * speed;
      this.spawnEnemyBullet(x, y, vx, vy, 5, color);
    }
  }

  // Getters
  getPlayerBullets() {
    return this.playerBullets;
  }

  getEnemyBullets() {
    return this.enemyBullets;
  }

  render(renderer) {
    // Player bullets
    for (const bullet of this.playerBullets) {
      renderer.drawBullet(bullet.x, bullet.y, bullet.radius, bullet.color, 'player');
    }

    // Enemy bullets
    for (const bullet of this.enemyBullets) {
      renderer.drawBullet(bullet.x, bullet.y, bullet.radius, bullet.color, 'enemy');
    }
  }
}

export const bullets = new Bullets();
