<script setup>
import Icon from './Icon.vue'

defineProps({
  label: { type: String, required: true },
  value: { type: String, default: '—' },
  sub: { type: String, default: '' },
  icon: { type: String, default: 'box' },
  hue: { type: Number, default: 245 }, // warna lencana ikon
  loading: Boolean,
})
</script>

<template>
  <div class="card stat">
    <div class="icon" :style="{ '--hue': hue }"><Icon :name="icon" :size="20" /></div>
    <div class="body">
      <p class="label">{{ label }}</p>
      <div v-if="loading" class="skel value-skel" />
      <p v-else class="value">{{ value }}</p>
      <p v-if="!loading && sub" class="sub" :title="sub">{{ sub }}</p>
    </div>
  </div>
</template>

<style scoped>
.stat { display: flex; align-items: center; gap: 0.9rem; padding: 1rem 1.1rem; min-width: 0; }
.icon {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: hsl(var(--hue) 75% 50% / 0.14);
  color: hsl(var(--hue) 75% 48%);
}
.body { min-width: 0; }
.label { color: var(--muted); font-size: 0.85rem; font-weight: 600; }
.value { font-size: 1.35rem; font-weight: 700; line-height: 1.3; overflow-wrap: anywhere; }
.sub {
  color: var(--muted);
  font-size: 0.8rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.skel {
  background: linear-gradient(90deg, var(--hover) 25%, var(--border) 50%, var(--hover) 75%);
  background-size: 200% 100%;
  animation: shimmer 1.2s infinite;
  border-radius: 6px;
}
.value-skel { width: 110px; height: 1.6rem; margin-top: 0.15rem; }
@keyframes shimmer {
  from { background-position: 200% 0; }
  to { background-position: -200% 0; }
}
</style>
