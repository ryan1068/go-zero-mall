<script setup lang="ts">
withDefaults(
  defineProps<{
    subtitle?: string
    size?: 'md' | 'lg'
    light?: boolean
  }>(),
  { subtitle: '', size: 'md', light: false },
)
</script>

<template>
  <div class="brand-logo" :class="[size, { light }]">
    <div class="seal" aria-hidden="true">
      <span>拾</span>
      <i />
    </div>
    <div class="brand-copy">
      <strong>拾光严选</strong>
      <small v-if="subtitle">{{ subtitle }}</small>
    </div>
  </div>
</template>

<style scoped>
.brand-logo {
  display: inline-flex;
  align-items: center;
  gap: 11px;
  line-height: 1;
}

.seal {
  position: relative;
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  border-radius: 13px;
  background: var(--ink);
  color: var(--cream);
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 700;
  letter-spacing: 0;
  box-shadow: 0 6px 14px rgba(27, 26, 23, 0.22);
  flex-shrink: 0;
}

.seal i {
  position: absolute;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--accent);
  right: -3px;
  top: -3px;
  border: 2px solid var(--bg);
  box-sizing: content-box;
}

.brand-copy {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.brand-copy strong {
  font-family: var(--font-display);
  font-size: 19px;
  font-weight: 700;
  letter-spacing: 0.5px;
  line-height: 1.1;
  color: var(--ink);
}

.brand-copy small {
  color: var(--muted);
  font-size: 8.5px;
  font-weight: 600;
  letter-spacing: 2.2px;
  line-height: 1.1;
  text-transform: uppercase;
}

.brand-logo.lg .seal {
  width: 56px;
  height: 56px;
  border-radius: 18px;
  font-size: 24px;
}

.brand-logo.lg .seal i {
  width: 9px;
  height: 9px;
  right: -4px;
  top: -4px;
}

.brand-logo.lg .brand-copy strong {
  font-size: 27px;
  letter-spacing: 0.8px;
}

.brand-logo.lg .brand-copy small {
  font-size: 11px;
  letter-spacing: 2.6px;
}

.brand-logo.light .seal {
  background: var(--cream);
  color: var(--ink);
  box-shadow: none;
}

.brand-logo.light .seal i {
  border-color: var(--ink);
}

.brand-logo.light .brand-copy strong {
  color: var(--cream);
}

.brand-logo.light .brand-copy small {
  color: rgba(255, 246, 233, 0.62);
}
</style>
