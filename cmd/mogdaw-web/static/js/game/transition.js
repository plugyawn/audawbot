// Transition animations for entering and exiting the game

class Transition {
  constructor() {
    this.game = null;
    this.canvas = null;
    this.ctx = null;
  }

  init(game) {
    this.game = game;
    this.canvas = game.canvas;
    this.ctx = game.ctx;
  }

  // Star warp enter animation
  async playEnter() {
    return new Promise((resolve) => {
      const duration = 1500; // 1.5 seconds
      const startTime = performance.now();

      // Star warp lines
      const lines = [];
      for (let i = 0; i < 100; i++) {
        lines.push({
          x: Math.random() * this.canvas.width,
          y: Math.random() * this.canvas.height,
          length: 0,
          maxLength: 50 + Math.random() * 200,
          angle: Math.atan2(
            this.canvas.height / 2 - (Math.random() * this.canvas.height),
            this.canvas.width / 2 - (Math.random() * this.canvas.width)
          ),
          speed: 500 + Math.random() * 1000,
          color: ['#ffffff', '#ffaaff', '#aaffff', '#00ffaa'][Math.floor(Math.random() * 4)]
        });
      }

      const animate = () => {
        const elapsed = performance.now() - startTime;
        const progress = Math.min(elapsed / duration, 1);

        // Clear with fade trail
        this.ctx.fillStyle = `rgba(10, 0, 16, ${0.3 + progress * 0.7})`;
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        // Phase 1: UI fades (0-0.3)
        // Phase 2: Star warp (0.2-0.8)
        // Phase 3: Flash and materialize (0.8-1.0)

        // Star warp effect
        if (progress > 0.1 && progress < 0.9) {
          const warpProgress = (progress - 0.1) / 0.8;

          this.ctx.lineWidth = 2;

          for (const line of lines) {
            // Calculate line stretch
            line.length = line.maxLength * warpProgress;

            // Move toward center
            const centerX = this.canvas.width / 2;
            const centerY = this.canvas.height / 2;

            const dx = centerX - line.x;
            const dy = centerY - line.y;
            const dist = Math.hypot(dx, dy);

            if (dist > 10) {
              line.x += (dx / dist) * line.speed * 0.016 * warpProgress;
              line.y += (dy / dist) * line.speed * 0.016 * warpProgress;
            }

            // Draw line
            const endX = line.x + Math.cos(line.angle + Math.PI) * line.length;
            const endY = line.y + Math.sin(line.angle + Math.PI) * line.length;

            const gradient = this.ctx.createLinearGradient(line.x, line.y, endX, endY);
            gradient.addColorStop(0, line.color);
            gradient.addColorStop(1, line.color + '00');

            this.ctx.strokeStyle = gradient;
            this.ctx.beginPath();
            this.ctx.moveTo(line.x, line.y);
            this.ctx.lineTo(endX, endY);
            this.ctx.stroke();
          }
        }

        // Flash at the end
        if (progress > 0.85) {
          const flashProgress = (progress - 0.85) / 0.15;
          const flashAlpha = Math.sin(flashProgress * Math.PI);

          this.ctx.fillStyle = `rgba(255, 255, 255, ${flashAlpha * 0.8})`;
          this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);
        }

        // Draw "ENTERING" text
        if (progress > 0.3 && progress < 0.8) {
          const textProgress = (progress - 0.3) / 0.5;
          const alpha = Math.sin(textProgress * Math.PI);

          this.ctx.font = "48px 'Orbitron', sans-serif";
          this.ctx.fillStyle = `rgba(0, 255, 170, ${alpha})`;
          this.ctx.textAlign = 'center';
          this.ctx.textBaseline = 'middle';
          this.ctx.fillText('ENTERING THE MUSIC', this.canvas.width / 2, this.canvas.height / 2);
        }

        if (progress < 1) {
          requestAnimationFrame(animate);
        } else {
          resolve();
        }
      };

      animate();
    });
  }

  // Exit animation
  async playExit(survived) {
    return new Promise((resolve) => {
      const duration = 1000;
      const startTime = performance.now();

      const animate = () => {
        const elapsed = performance.now() - startTime;
        const progress = Math.min(elapsed / duration, 1);

        // Fade to black
        this.ctx.fillStyle = `rgba(10, 0, 16, ${progress * 0.3})`;
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        // Zoom out effect
        if (progress < 0.5) {
          // Draw shrinking circle
          const radius = (1 - progress * 2) * Math.max(this.canvas.width, this.canvas.height);
          this.ctx.fillStyle = 'rgba(0, 255, 170, 0.1)';
          this.ctx.beginPath();
          this.ctx.arc(this.canvas.width / 2, this.canvas.height / 2, radius, 0, Math.PI * 2);
          this.ctx.fill();
        }

        // Show exit text
        if (progress > 0.3) {
          const textAlpha = Math.min((progress - 0.3) / 0.3, 1);
          const text = survived ? 'ESCAPED' : 'GAME OVER';
          const color = survived ? '#00ffaa' : '#ff4444';

          this.ctx.font = "64px 'Orbitron', sans-serif";
          this.ctx.fillStyle = color + Math.floor(textAlpha * 255).toString(16).padStart(2, '0');
          this.ctx.textAlign = 'center';
          this.ctx.textBaseline = 'middle';
          this.ctx.fillText(text, this.canvas.width / 2, this.canvas.height / 2);
        }

        if (progress < 1) {
          requestAnimationFrame(animate);
        } else {
          // Clear completely
          this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
          resolve();
        }
      };

      animate();
    });
  }
}

export const transition = new Transition();
