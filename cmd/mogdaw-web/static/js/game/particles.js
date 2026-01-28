// Particle system for explosions, effects, and visual feedback

class Particles {
  constructor() {
    this.game = null;
    this.particles = [];
    this.maxParticles = 1000;
  }

  init(game) {
    this.game = game;
  }

  reset() {
    this.particles = [];
  }

  update(dt) {
    for (const p of this.particles) {
      // Update position
      p.x += p.vx * dt;
      p.y += p.vy * dt;

      // Apply gravity
      if (p.gravity) {
        p.vy += p.gravity * dt;
      }

      // Apply friction
      if (p.friction) {
        p.vx *= (1 - p.friction * dt);
        p.vy *= (1 - p.friction * dt);
      }

      // Update life
      p.life -= dt;
      p.alpha = Math.max(0, p.life / p.maxLife);

      // Update size
      if (p.shrink) {
        p.size = p.initialSize * p.alpha;
      }

      // Update rotation
      if (p.rotationSpeed) {
        p.rotation += p.rotationSpeed * dt;
      }
    }

    // Remove dead particles
    this.particles = this.particles.filter(p => p.life > 0);
  }

  spawn(options) {
    if (this.particles.length >= this.maxParticles) return;

    const particle = {
      x: options.x || 0,
      y: options.y || 0,
      vx: options.vx || 0,
      vy: options.vy || 0,
      size: options.size || 5,
      initialSize: options.size || 5,
      color: options.color || '#ffffff',
      alpha: 1,
      life: options.life || 1,
      maxLife: options.life || 1,
      gravity: options.gravity || 0,
      friction: options.friction || 0,
      shrink: options.shrink !== false,
      rotation: options.rotation || 0,
      rotationSpeed: options.rotationSpeed || 0,
      type: options.type || 'circle'
    };

    this.particles.push(particle);
    return particle;
  }

  // Explosion effect
  spawnExplosion(x, y, color = '#ff4400', count = 20) {
    for (let i = 0; i < count; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 50 + Math.random() * 200;
      const size = 3 + Math.random() * 8;

      this.spawn({
        x,
        y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed,
        size,
        color,
        life: 0.5 + Math.random() * 0.5,
        gravity: 100,
        friction: 2
      });
    }

    // Central flash
    this.spawn({
      x,
      y,
      vx: 0,
      vy: 0,
      size: 30,
      color: '#ffffff',
      life: 0.15,
      shrink: true
    });
  }

  // Player hit effect
  spawnPlayerHit(x, y) {
    // Green particles flying out
    for (let i = 0; i < 30; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 100 + Math.random() * 300;

      this.spawn({
        x,
        y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed,
        size: 4 + Math.random() * 6,
        color: '#00ffaa',
        life: 0.8 + Math.random() * 0.4,
        friction: 3
      });
    }

    // White flash
    this.spawn({
      x,
      y,
      vx: 0,
      vy: 0,
      size: 50,
      color: '#ffffff',
      life: 0.2,
      shrink: true
    });
  }

  // Graze effect (near miss)
  spawnGraze(x, y) {
    for (let i = 0; i < 5; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 30 + Math.random() * 50;

      this.spawn({
        x,
        y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed,
        size: 2 + Math.random() * 3,
        color: '#ffffff',
        life: 0.3,
        friction: 5
      });
    }
  }

  // Hit effect (enemy taking damage)
  spawnHit(x, y) {
    for (let i = 0; i < 8; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 40 + Math.random() * 80;

      this.spawn({
        x,
        y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed,
        size: 2 + Math.random() * 4,
        color: '#ffaa00',
        life: 0.25,
        friction: 4
      });
    }
  }

  // Beat pulse effect
  spawnBeatPulse(x, y, color, size = 20) {
    this.spawn({
      x,
      y,
      vx: 0,
      vy: 0,
      size,
      color,
      life: 0.3,
      shrink: false, // Actually grow
      type: 'ring'
    });
  }

  // Trail effect
  spawnTrail(x, y, color, size = 3) {
    this.spawn({
      x: x + (Math.random() - 0.5) * 10,
      y: y + (Math.random() - 0.5) * 10,
      vx: (Math.random() - 0.5) * 20,
      vy: (Math.random() - 0.5) * 20,
      size,
      color,
      life: 0.2,
      friction: 5
    });
  }

  // Spark effect
  spawnSparks(x, y, color, count = 10, direction = null) {
    for (let i = 0; i < count; i++) {
      let angle;
      if (direction !== null) {
        angle = direction + (Math.random() - 0.5) * Math.PI * 0.5;
      } else {
        angle = Math.random() * Math.PI * 2;
      }

      const speed = 100 + Math.random() * 200;

      this.spawn({
        x,
        y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed,
        size: 1 + Math.random() * 3,
        color,
        life: 0.3 + Math.random() * 0.3,
        gravity: 200,
        friction: 2
      });
    }
  }

  render(renderer) {
    try {
      const ctx = renderer.ctx;
      ctx.save(); // Save context state

      for (const p of this.particles) {
        if (p.type === 'ring') {
          // Ring particle (expanding circle)
          const expandedSize = (p.initialSize || 20) * (1 + (1 - (p.alpha || 1)) * 3);
          ctx.globalAlpha = (p.alpha || 1) * 0.5;
          renderer.drawCircle(p.x, p.y, expandedSize, p.color || '#ffffff', false);
        } else {
          ctx.globalAlpha = p.alpha || 1;
          renderer.drawParticle(p);
        }
      }

      ctx.restore(); // Restore context state
    } catch (err) {
      console.error('Particle render error:', err);
      renderer.ctx.globalAlpha = 1; // Reset just in case
    }
  }
}

export const particles = new Particles();
