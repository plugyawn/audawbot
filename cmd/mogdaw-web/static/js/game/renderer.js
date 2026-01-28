// Immersive PS1-Style Renderer
// Dynamic colors, nebulae, pulsing effects driven by music

class Renderer {
  constructor() {
    this.canvas = null;
    this.ctx = null;
    this.width = 0;
    this.height = 0;

    // PS1 effects
    this.vertexJitter = 1.5;

    // Starfield layers
    this.stars = [];
    this.numStars = 300;

    // Nebula clouds
    this.nebulae = [];

    // Grid
    this.gridOffset = 0;

    // Screen effects
    this.shakeAmount = 0;
    this.shakeDuration = 0;
    this.pulseAmount = 0;

    // Music-driven state
    this.musicState = {
      intensity: 0,
      pulse: 0,
      darkness: 0.5,
      hasLowEnd: false,
      flowAngle: 0,
    };

    // Dynamic colors (shift with music)
    this.baseColors = {
      background: { h: 270, s: 80, l: 5 },  // Deep purple-black
      stars: [
        { h: 0, s: 0, l: 100 },    // White
        { h: 300, s: 60, l: 80 },  // Pink
        { h: 180, s: 60, l: 80 },  // Cyan
        { h: 60, s: 60, l: 80 },   // Yellow
      ],
      grid: { h: 160, s: 100, l: 50 }, // Cyan-green
    };

    // Ambient glow
    this.glowTime = 0;
  }

  init(canvas, ctx) {
    this.canvas = canvas;
    this.ctx = ctx;
    this.width = canvas.width;
    this.height = canvas.height;

    this.generateStars();
    this.generateNebulae();
  }

  resize(width, height) {
    this.width = width;
    this.height = height;
    this.generateStars();
    this.generateNebulae();
  }

  setMusicState(state) {
    this.musicState = { ...this.musicState, ...state };
  }

  generateStars() {
    this.stars = [];
    for (let i = 0; i < this.numStars; i++) {
      const colorIdx = Math.floor(Math.random() * this.baseColors.stars.length);
      this.stars.push({
        x: Math.random() * this.width,
        y: Math.random() * this.height,
        z: Math.random() * 3 + 0.5,
        size: Math.random() * 2 + 0.5,
        colorIdx,
        twinklePhase: Math.random() * Math.PI * 2,
        twinkleSpeed: 1 + Math.random() * 2,
      });
    }
  }

  generateNebulae() {
    this.nebulae = [];
    const count = 5;
    for (let i = 0; i < count; i++) {
      this.nebulae.push({
        x: Math.random() * this.width,
        y: Math.random() * this.height * 0.7,
        radius: 100 + Math.random() * 200,
        hue: Math.random() * 360,
        drift: {
          x: (Math.random() - 0.5) * 0.2,
          y: 0.1 + Math.random() * 0.2,
        },
        phase: Math.random() * Math.PI * 2,
      });
    }
  }

  clear() {
    const ctx = this.ctx;
    const ms = this.musicState;

    // Apply screen shake
    ctx.save();
    if (this.shakeAmount > 0) {
      const offsetX = (Math.random() - 0.5) * this.shakeAmount * 2;
      const offsetY = (Math.random() - 0.5) * this.shakeAmount * 2;
      ctx.translate(offsetX, offsetY);
    }

    // Dynamic background color based on music
    const bgHue = this.baseColors.background.h + (ms.hasLowEnd ? 20 : 0);
    const bgLight = this.baseColors.background.l + ms.intensity * 3;
    ctx.fillStyle = `hsl(${bgHue}, ${this.baseColors.background.s}%, ${bgLight}%)`;
    ctx.fillRect(-10, -10, this.width + 20, this.height + 20);
  }

  drawStarfield(time) {
    const ctx = this.ctx;
    const ms = this.musicState;
    this.glowTime = time;

    // Draw nebulae first (background layer)
    this.drawNebulae(time);

    // Update and draw stars
    for (const star of this.stars) {
      // Move star with parallax
      star.y += star.z * (1 + ms.intensity * 2);

      // Wrap around
      if (star.y > this.height) {
        star.y = -10;
        star.x = Math.random() * this.width;
      }

      // Twinkle effect - more intense with music
      const twinkle = Math.sin(time * star.twinkleSpeed + star.twinklePhase);
      const twinkleIntensity = 0.5 + ms.pulse * 0.3;
      const alpha = 0.4 + twinkle * twinkleIntensity * 0.4 + ms.intensity * 0.2;

      // Color shifts with music
      const baseColor = this.baseColors.stars[star.colorIdx];
      const hueShift = ms.hasLowEnd ? 30 : 0;
      const satBoost = ms.intensity * 20;

      // PS1 jitter
      const jx = star.x + (Math.random() - 0.5) * this.vertexJitter;
      const jy = star.y + (Math.random() - 0.5) * this.vertexJitter;

      // Size pulses with beat
      const pulsedSize = star.size * (1 + ms.pulse * 0.3);

      ctx.beginPath();
      ctx.fillStyle = `hsla(${baseColor.h + hueShift}, ${Math.min(100, baseColor.s + satBoost)}%, ${baseColor.l}%, ${alpha})`;
      ctx.arc(jx, jy, pulsedSize, 0, Math.PI * 2);
      ctx.fill();

      // Add glow for brighter stars
      if (star.size > 1.5 && ms.intensity > 0.3) {
        ctx.beginPath();
        const gradient = ctx.createRadialGradient(jx, jy, 0, jx, jy, pulsedSize * 4);
        gradient.addColorStop(0, `hsla(${baseColor.h + hueShift}, 100%, 80%, ${alpha * 0.3})`);
        gradient.addColorStop(1, 'transparent');
        ctx.fillStyle = gradient;
        ctx.arc(jx, jy, pulsedSize * 4, 0, Math.PI * 2);
        ctx.fill();
      }
    }
  }

  drawNebulae(time) {
    const ctx = this.ctx;
    const ms = this.musicState;

    for (const nebula of this.nebulae) {
      // Drift nebulae
      nebula.x += nebula.drift.x;
      nebula.y += nebula.drift.y;
      nebula.phase += 0.01;

      // Wrap around
      if (nebula.y > this.height + nebula.radius) {
        nebula.y = -nebula.radius;
        nebula.x = Math.random() * this.width;
        nebula.hue = Math.random() * 360;
      }
      if (nebula.x < -nebula.radius) nebula.x = this.width + nebula.radius;
      if (nebula.x > this.width + nebula.radius) nebula.x = -nebula.radius;

      // Pulsing radius
      const pulseRadius = nebula.radius * (1 + Math.sin(nebula.phase) * 0.1 + ms.pulse * 0.2);

      // Color influenced by music
      const hue = nebula.hue + (ms.hasLowEnd ? 40 : 0) + Math.sin(time * 0.5) * 20;
      const alpha = 0.05 + ms.intensity * 0.1;

      // Draw nebula as gradient
      const gradient = ctx.createRadialGradient(
        nebula.x, nebula.y, 0,
        nebula.x, nebula.y, pulseRadius
      );
      gradient.addColorStop(0, `hsla(${hue}, 70%, 50%, ${alpha})`);
      gradient.addColorStop(0.5, `hsla(${hue + 30}, 60%, 40%, ${alpha * 0.5})`);
      gradient.addColorStop(1, 'transparent');

      ctx.fillStyle = gradient;
      ctx.beginPath();
      ctx.arc(nebula.x, nebula.y, pulseRadius, 0, Math.PI * 2);
      ctx.fill();
    }
  }

  drawGrid(time) {
    const ctx = this.ctx;
    const ms = this.musicState;
    const centerX = this.width / 2;
    const horizon = this.height * 0.35;

    // Grid speed based on music
    this.gridOffset = (time * (50 + ms.intensity * 100)) % 100;

    // Grid color shifts with music
    const gridHue = this.baseColors.grid.h + (ms.hasLowEnd ? 60 : 0);
    const gridAlpha = 0.1 + ms.intensity * 0.2;

    ctx.strokeStyle = `hsla(${gridHue}, 100%, 50%, ${gridAlpha})`;
    ctx.lineWidth = 1;

    // Horizontal lines with perspective
    const numHLines = 25;
    for (let i = 0; i < numHLines; i++) {
      const t = (i + this.gridOffset / 100) / numHLines;
      const y = horizon + Math.pow(t, 1.5) * (this.height - horizon);
      const lineAlpha = Math.pow(t, 0.5) * gridAlpha * (1 + ms.pulse * 0.5);

      ctx.globalAlpha = lineAlpha;
      ctx.beginPath();
      ctx.moveTo(0, y);
      ctx.lineTo(this.width, y);
      ctx.stroke();
    }

    // Vertical lines converging to horizon
    const numVLines = 20;
    for (let i = -numVLines; i <= numVLines; i++) {
      const spread = 2;
      const bottomX = centerX + (i / numVLines) * this.width * spread;
      const lineAlpha = gridAlpha * 0.5;

      ctx.globalAlpha = lineAlpha;
      ctx.beginPath();
      ctx.moveTo(centerX, horizon);
      ctx.lineTo(bottomX, this.height);
      ctx.stroke();
    }

    ctx.globalAlpha = 1;
  }

  // Draw shapes with PS1 vertex jitter
  drawCircle(x, y, radius, color, filled = true) {
    const ctx = this.ctx;
    const jitter = this.vertexJitter;

    const jx = x + (Math.random() - 0.5) * jitter;
    const jy = y + (Math.random() - 0.5) * jitter;

    ctx.beginPath();
    ctx.arc(jx, jy, radius, 0, Math.PI * 2);

    if (filled) {
      ctx.fillStyle = color;
      ctx.fill();
    } else {
      ctx.strokeStyle = color;
      ctx.lineWidth = 2;
      ctx.stroke();
    }
  }

  drawPolygon(x, y, radius, sides, rotation, color, filled = true) {
    const ctx = this.ctx;
    const jitter = this.vertexJitter;

    ctx.beginPath();
    for (let i = 0; i < sides; i++) {
      const angle = rotation + (i / sides) * Math.PI * 2;
      const px = x + Math.cos(angle) * radius + (Math.random() - 0.5) * jitter;
      const py = y + Math.sin(angle) * radius + (Math.random() - 0.5) * jitter;

      if (i === 0) ctx.moveTo(px, py);
      else ctx.lineTo(px, py);
    }
    ctx.closePath();

    if (filled) {
      ctx.fillStyle = color;
      ctx.fill();
    } else {
      ctx.strokeStyle = color;
      ctx.lineWidth = 2;
      ctx.stroke();
    }
  }

  drawDiamond(x, y, size, rotation, color) {
    this.drawPolygon(x, y, size, 4, rotation, color);
  }

  drawShip(x, y, size, rotation, color, engineGlow = 1) {
    const ctx = this.ctx;
    const jitter = this.vertexJitter;
    const ms = this.musicState;

    const points = [
      { x: 0, y: -size },
      { x: -size * 0.7, y: size * 0.7 },
      { x: 0, y: size * 0.3 },
      { x: size * 0.7, y: size * 0.7 }
    ];

    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(rotation);

    // Engine glow - pulses with music
    if (engineGlow > 0) {
      const glowIntensity = engineGlow * (1 + ms.pulse * 0.5);
      const glowRadius = size * 0.5 * glowIntensity;
      const gradient = ctx.createRadialGradient(0, size * 0.5, 0, 0, size * 0.5, glowRadius);
      gradient.addColorStop(0, `rgba(255, 150, 50, ${0.8 * glowIntensity})`);
      gradient.addColorStop(0.5, `rgba(255, 100, 0, ${0.4 * glowIntensity})`);
      gradient.addColorStop(1, 'rgba(255, 50, 0, 0)');
      ctx.fillStyle = gradient;
      ctx.beginPath();
      ctx.arc(0, size * 0.5, glowRadius, 0, Math.PI * 2);
      ctx.fill();
    }

    // Ship body
    ctx.beginPath();
    points.forEach((p, i) => {
      const jx = p.x + (Math.random() - 0.5) * jitter;
      const jy = p.y + (Math.random() - 0.5) * jitter;
      if (i === 0) ctx.moveTo(jx, jy);
      else ctx.lineTo(jx, jy);
    });
    ctx.closePath();
    ctx.fillStyle = color;
    ctx.fill();

    // Highlight
    ctx.strokeStyle = 'rgba(255, 255, 255, 0.5)';
    ctx.lineWidth = 1;
    ctx.stroke();

    ctx.restore();
  }

  drawBullet(x, y, radius, color, type = 'circle') {
    const ctx = this.ctx;
    const ms = this.musicState;

    // Glow intensity based on music
    const glowMult = 1 + ms.intensity * 0.5;

    // Glow effect
    const gradient = ctx.createRadialGradient(x, y, 0, x, y, radius * 2 * glowMult);
    gradient.addColorStop(0, color);
    gradient.addColorStop(0.5, color + '80');
    gradient.addColorStop(1, color + '00');

    ctx.fillStyle = gradient;
    ctx.beginPath();
    ctx.arc(x, y, radius * 2 * glowMult, 0, Math.PI * 2);
    ctx.fill();

    // Core
    this.drawCircle(x, y, radius, color);
  }

  drawEnemy(enemy) {
    const { x, y, radius, color, type, rotation } = enemy;
    const ms = this.musicState;

    // Enemy glow
    const glowRadius = radius * 1.5;
    const gradient = this.ctx.createRadialGradient(x, y, radius * 0.5, x, y, glowRadius);
    gradient.addColorStop(0, color + 'aa');
    gradient.addColorStop(1, color + '00');
    this.ctx.fillStyle = gradient;
    this.ctx.beginPath();
    this.ctx.arc(x, y, glowRadius, 0, Math.PI * 2);
    this.ctx.fill();

    switch (type) {
      case 'chaser':
        this.drawPolygon(x, y, radius, 6, rotation, color);
        break;
      case 'spiral':
        this.drawPolygon(x, y, radius, 5, rotation, color);
        break;
      case 'crystal':
        this.drawDiamond(x, y, radius, rotation, color);
        break;
      default:
        this.drawCircle(x, y, radius, color);
    }

    // Health bar
    if (enemy.maxHp > 1 && enemy.hp < enemy.maxHp) {
      const healthPercent = enemy.hp / enemy.maxHp;
      const barWidth = radius * 2;
      const barHeight = 3;

      this.ctx.fillStyle = 'rgba(0, 0, 0, 0.5)';
      this.ctx.fillRect(x - barWidth / 2, y - radius - 8, barWidth, barHeight);

      this.ctx.fillStyle = color;
      this.ctx.fillRect(x - barWidth / 2, y - radius - 8, barWidth * healthPercent, barHeight);
    }
  }

  drawParticle(particle) {
    const { x, y, size, color, alpha } = particle;
    this.ctx.globalAlpha = alpha;
    this.drawCircle(x, y, size, color);
    this.ctx.globalAlpha = 1;
  }

  // Screen effects
  shake(amount, duration) {
    this.shakeAmount = Math.max(this.shakeAmount, amount);
    this.shakeDuration = duration;
  }

  pulse(amount) {
    this.pulseAmount = amount;
  }

  applyEffects() {
    const ctx = this.ctx;
    const ms = this.musicState;

    // Update shake
    if (this.shakeAmount > 0) {
      this.shakeAmount *= 0.9;
      if (this.shakeAmount < 0.1) this.shakeAmount = 0;
    }

    ctx.restore();

    // Beat visualizer bars at bottom
    this.drawBeatVisualizer();

    // Pulse overlay
    if (this.pulseAmount > 0) {
      ctx.fillStyle = `rgba(255, 255, 255, ${this.pulseAmount * 0.1})`;
      ctx.fillRect(0, 0, this.width, this.height);
      this.pulseAmount *= 0.9;
    }

    // Scanlines
    this.drawScanlines();

    // Vignette - stronger with intensity
    this.drawVignette();

    // Color aberration on high intensity
    if (ms.intensity > 0.7) {
      this.drawChromaticAberration();
    }
  }

  drawBeatVisualizer() {
    const ctx = this.ctx;
    const ms = this.musicState;
    const barCount = 32;
    const barWidth = this.width / barCount;
    const maxHeight = 80;

    // Draw bars along the top edge
    for (let i = 0; i < barCount; i++) {
      const x = i * barWidth;

      // Create varied heights based on position and beat
      const posPhase = Math.sin(i * 0.3 + (ms.time || 0) * 2) * 0.5 + 0.5;
      const beatFactor = ms.pulse || 0;
      const sixteenthFactor = ms.sixteenthPulse || 0;

      // Mix of steady wave and beat response
      const height = maxHeight * (
        0.2 +                          // Base height
        posPhase * 0.3 +               // Wavy pattern
        beatFactor * 0.4 +             // Beat pulse
        sixteenthFactor * 0.1          // Hi-hat shimmer
      ) * (0.5 + ms.intensity * 0.5);

      // Color shifts with position and beat
      const hue = (i * 10 + (ms.beat || 0) * 30) % 360;
      const sat = 70 + beatFactor * 30;
      const light = 50 + beatFactor * 20;

      // Draw bar with gradient
      const gradient = ctx.createLinearGradient(x, 0, x, height);
      gradient.addColorStop(0, `hsla(${hue}, ${sat}%, ${light}%, 0.8)`);
      gradient.addColorStop(1, `hsla(${hue}, ${sat}%, ${light}%, 0)`);

      ctx.fillStyle = gradient;
      ctx.fillRect(x, 0, barWidth - 1, height);
    }

    // Draw bars along the bottom edge (mirrored, smaller)
    for (let i = 0; i < barCount; i++) {
      const x = i * barWidth;
      const posPhase = Math.sin(i * 0.3 + (ms.time || 0) * 2 + Math.PI) * 0.5 + 0.5;
      const beatFactor = ms.pulse || 0;

      const height = (maxHeight * 0.5) * (
        0.2 + posPhase * 0.3 + beatFactor * 0.5
      ) * (0.5 + ms.intensity * 0.5);

      const hue = (i * 10 + (ms.beat || 0) * 30 + 180) % 360;

      const gradient = ctx.createLinearGradient(x, this.height, x, this.height - height);
      gradient.addColorStop(0, `hsla(${hue}, 80%, 60%, 0.6)`);
      gradient.addColorStop(1, `hsla(${hue}, 80%, 60%, 0)`);

      ctx.fillStyle = gradient;
      ctx.fillRect(x, this.height - height, barWidth - 1, height);
    }

    // Center pulse ring on big beats
    if ((ms.pulse || 0) > 0.7) {
      const cx = this.width / 2;
      const cy = this.height / 2;
      const ringRadius = 50 + (1 - ms.pulse) * 200;
      const ringAlpha = ms.pulse * 0.3;

      ctx.beginPath();
      ctx.strokeStyle = `rgba(255, 255, 255, ${ringAlpha})`;
      ctx.lineWidth = 2 + ms.pulse * 3;
      ctx.arc(cx, cy, ringRadius, 0, Math.PI * 2);
      ctx.stroke();
    }
  }

  drawScanlines() {
    const ctx = this.ctx;
    const ms = this.musicState;
    const alpha = 0.08 + ms.intensity * 0.04;

    ctx.fillStyle = `rgba(0, 0, 0, ${alpha})`;
    for (let y = 0; y < this.height; y += 3) {
      ctx.fillRect(0, y, this.width, 1);
    }
  }

  drawVignette() {
    const ctx = this.ctx;
    const ms = this.musicState;

    const innerRadius = this.height * (0.4 - ms.intensity * 0.1);
    const outerRadius = this.height * (0.9 + ms.intensity * 0.1);

    const gradient = ctx.createRadialGradient(
      this.width / 2, this.height / 2, innerRadius,
      this.width / 2, this.height / 2, outerRadius
    );
    gradient.addColorStop(0, 'rgba(0, 0, 0, 0)');
    gradient.addColorStop(1, `rgba(0, 0, 0, ${0.4 + ms.darkness * 0.2})`);

    ctx.fillStyle = gradient;
    ctx.fillRect(0, 0, this.width, this.height);
  }

  drawChromaticAberration() {
    // Subtle color fringing effect
    // This would require more complex canvas manipulation
    // For now, just add a subtle color tint
    const ctx = this.ctx;
    ctx.fillStyle = 'rgba(255, 0, 100, 0.02)';
    ctx.fillRect(2, 0, this.width, this.height);
    ctx.fillStyle = 'rgba(0, 100, 255, 0.02)';
    ctx.fillRect(-2, 0, this.width, this.height);
  }
}

export const renderer = new Renderer();
