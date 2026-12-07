<script setup>
import { computed } from 'vue'
import { rupiah, compact } from '../utils/format'

const props = defineProps({
  buckets: { type: Array, default: () => [] }, // [{ min, max, count }]
  loading: Boolean,
})

const shown = computed(() => props.buckets.filter((b) => b.max >= b.min))
const maxCount = computed(() => Math.max(0, ...shown.value.map((b) => b.count)))
const isEmpty = computed(() => maxCount.value === 0)

// Batang yang berisi minimal terlihat sedikit, supaya tidak hilang di antara batang tinggi
const heightPct = (count) => (count === 0 ? 0 : Math.max((count / maxCount.value) * 100, 4))
</script>

<template>
  <div v-if="loading" class="chart skeleton" aria-busy="true" />

  <p v-else-if="isEmpty" class="empty">Belum ada data harga untuk ditampilkan.</p>

  <div v-else class="chart" role="img" aria-label="Grafik batang sebaran harga produk">
    <div
      v-for="(b, i) in shown"
      :key="i"
      class="col"
      :title="`${rupiah(b.min)} – ${rupiah(b.max)}: ${b.count} produk`"
    >
      <span class="count">{{ b.count }}</span>
      <div class="track">
        <div class="bar" :style="{ height: heightPct(b.count) + '%' }" />
      </div>
      <span class="range">{{ compact(b.min) }}–{{ compact(b.max) }}</span>
    </div>
  </div>
</template>

<style scoped>
.chart { display: flex; align-items: stretch; gap: 0.75rem; height: 210px; }
.skeleton {
  border-radius: 10px;
  background: linear-gradient(90deg, var(--hover) 25%, var(--border) 50%, var(--hover) 75%);
  background-size: 200% 100%;
  animation: shimmer 1.2s infinite;
}
@keyframes shimmer {
  from { background-position: 200% 0; }
  to { background-position: -200% 0; }
}

.col { flex: 1; min-width: 0; display: flex; flex-direction: column; align-items: center; gap: 0.35rem; }
.count { font-size: 0.85rem; font-weight: 700; }
.track { flex: 1; width: 100%; display: flex; align-items: flex-end; }
.bar {
  width: 100%;
  border-radius: 8px 8px 3px 3px;
  background: linear-gradient(180deg, var(--primary), color-mix(in srgb, var(--primary) 55%, transparent));
  transition: height 0.3s ease, filter 0.15s;
}
.col:hover .bar { filter: brightness(1.12); }
.range {
  max-width: 100%;
  font-size: 0.75rem;
  color: var(--muted);
  text-align: center;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.empty { padding: 2.5rem 0; text-align: center; color: var(--muted); }

@media (max-width: 560px) {
  .chart { gap: 0.4rem; }
  .range { font-size: 0.65rem; }
}
</style>
