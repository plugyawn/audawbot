// MogDAW Effects - Rotary knob component and effects panel

import { state } from './state.js';

class EffectsManager {
  constructor() {
    this.container = null;
    this.knobs = new Map();
    this.presets = {
      default: { freq: 0.5, res: 0.3, delay: 0.0, reverb: 0.2 },
      clean: { freq: 0.7, res: 0.1, delay: 0.0, reverb: 0.1 },
      lofi: { freq: 0.3, res: 0.2, delay: 0.1, reverb: 0.4 },
      spacey: { freq: 0.5, res: 0.5, delay: 0.3, reverb: 0.6 },
      aggressive: { freq: 0.8, res: 0.7, delay: 0.0, reverb: 0.1 },
      ambient: { freq: 0.4, res: 0.2, delay: 0.4, reverb: 0.8 },
    };
  }

  init(containerSelector) {
    this.container = document.querySelector(containerSelector);
    if (!this.container) return;

    this.render();
    this.subscribeToState();

    // Start collapsed by default
    this.container.classList.add('collapsed');
  }

  render() {
    this.container.innerHTML = `
      <button class="effects-toggle" id="effectsToggle">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M6 9l6 6 6-6"/>
        </svg>
        <span>Effects</span>
      </button>
      <div class="effects-content">
        <div class="knob-group">
          ${this.renderKnob('freq', 'FREQ', 0.5, 'Hz')}
          ${this.renderKnob('res', 'RES', 0.3, '')}
          ${this.renderKnob('delay', 'DELAY', 0.0, 'ms')}
          ${this.renderKnob('reverb', 'REVERB', 0.2, '')}
        </div>
        <div class="preset-selector">
          <span class="preset-label">Preset</span>
          <select class="preset-select" id="presetSelect">
            ${Object.keys(this.presets).map(name =>
              `<option value="${name}">${name.charAt(0).toUpperCase() + name.slice(1)}</option>`
            ).join('')}
          </select>
        </div>
      </div>
    `;

    this.bindEvents();
    this.initKnobs();
  }

  renderKnob(id, label, value, unit) {
    const angle = this.valueToAngle(value);
    const arcLength = this.valueToArcLength(value);

    return `
      <div class="knob" data-knob="${id}">
        <div class="knob-control">
          <svg class="knob-svg" viewBox="0 0 48 48">
            <!-- Track (background arc) -->
            <circle class="knob-track" cx="24" cy="24" r="20"
              stroke-dasharray="94.25" stroke-dashoffset="31.42"
              transform="rotate(135 24 24)" />
            <!-- Fill (value arc) -->
            <circle class="knob-fill" cx="24" cy="24" r="20"
              stroke-dasharray="94.25" stroke-dashoffset="${94.25 - arcLength}"
              transform="rotate(135 24 24)" />
            <!-- Center circle -->
            <circle class="knob-center" cx="24" cy="24" r="12" />
            <!-- Indicator dot -->
            <circle class="knob-indicator" cx="24" cy="8" r="2"
              transform="rotate(${angle} 24 24)" />
          </svg>
        </div>
        <div class="knob-label">${label}</div>
        <div class="knob-value">${this.formatValue(value, unit)}</div>
      </div>
    `;
  }

  valueToAngle(value) {
    // Map 0-1 to -135 to 135 degrees
    return -135 + (value * 270);
  }

  valueToArcLength(value) {
    // Arc covers 270 degrees (3/4 of circle)
    // Total arc length for r=20 at 270deg = 2 * PI * 20 * (270/360) = ~94.25
    const maxArc = 94.25 * (270 / 360);
    return value * maxArc;
  }

  formatValue(value, unit) {
    const percentage = Math.round(value * 100);
    return unit ? `${percentage}${unit}` : `${percentage}%`;
  }

  initKnobs() {
    const knobElements = this.container.querySelectorAll('.knob');

    knobElements.forEach(knobEl => {
      const id = knobEl.dataset.knob;
      const effects = state.get('effects');
      const initialValue = effects[id] ?? 0.5;

      const knobState = {
        value: initialValue,
        isDragging: false,
        startY: 0,
        startValue: 0,
      };

      this.knobs.set(id, { element: knobEl, state: knobState });

      // Mouse events
      const control = knobEl.querySelector('.knob-control');

      control.addEventListener('mousedown', (e) => {
        e.preventDefault();
        knobState.isDragging = true;
        knobState.startY = e.clientY;
        knobState.startValue = knobState.value;
        knobEl.classList.add('dragging');
        document.body.style.cursor = 'ns-resize';
      });

      // Double-click to reset
      control.addEventListener('dblclick', () => {
        this.setKnobValue(id, 0.5);
      });
    });

    // Global mouse move/up
    document.addEventListener('mousemove', (e) => this.handleMouseMove(e));
    document.addEventListener('mouseup', () => this.handleMouseUp());
  }

  handleMouseMove(e) {
    this.knobs.forEach((knob, id) => {
      if (knob.state.isDragging) {
        const deltaY = knob.state.startY - e.clientY;
        const sensitivity = 0.005;
        let newValue = knob.state.startValue + (deltaY * sensitivity);
        newValue = Math.max(0, Math.min(1, newValue));
        this.setKnobValue(id, newValue);
      }
    });
  }

  handleMouseUp() {
    this.knobs.forEach((knob) => {
      if (knob.state.isDragging) {
        knob.state.isDragging = false;
        knob.element.classList.remove('dragging');
        document.body.style.cursor = '';
      }
    });
  }

  setKnobValue(id, value) {
    const knob = this.knobs.get(id);
    if (!knob) return;

    knob.state.value = value;

    // Update visuals
    const angle = this.valueToAngle(value);
    const arcLength = this.valueToArcLength(value);

    const indicator = knob.element.querySelector('.knob-indicator');
    const fill = knob.element.querySelector('.knob-fill');
    const valueDisplay = knob.element.querySelector('.knob-value');

    if (indicator) {
      indicator.setAttribute('transform', `rotate(${angle} 24 24)`);
    }

    if (fill) {
      fill.setAttribute('stroke-dashoffset', 94.25 - arcLength);
    }

    if (valueDisplay) {
      valueDisplay.textContent = this.formatValue(value, '');
    }

    // Update state
    state.update('effects', effects => ({
      ...effects,
      [id]: value,
    }));
  }

  bindEvents() {
    // Toggle panel
    const toggle = document.getElementById('effectsToggle');
    toggle?.addEventListener('click', () => {
      const expanded = state.get('effectsExpanded');
      state.set('effectsExpanded', !expanded);
      this.container.classList.toggle('collapsed', expanded);
    });

    // Preset selector
    const presetSelect = document.getElementById('presetSelect');
    presetSelect?.addEventListener('change', (e) => {
      this.applyPreset(e.target.value);
    });
  }

  applyPreset(presetName) {
    const preset = this.presets[presetName];
    if (!preset) return;

    state.set('selectedPreset', presetName);

    Object.entries(preset).forEach(([id, value]) => {
      this.setKnobValue(id, value);
    });
  }

  subscribeToState() {
    state.subscribe('effectsExpanded', (expanded) => {
      this.container?.classList.toggle('collapsed', !expanded);
    });
  }

  getEffectValues() {
    return state.get('effects');
  }
}

export const effects = new EffectsManager();
