<script setup>
import { computed } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  page: { type: Number, required: true },
  totalPages: { type: Number, required: true },
})
const emit = defineEmits(['change'])

// Contoh hasil: 1 … 4 5 6 … 20  (halaman pertama, terakhir, dan sekitar halaman aktif)
const items = computed(() => {
  const t = props.totalPages
  const c = props.page
  if (t <= 7) return Array.from({ length: t }, (_, i) => i + 1)

  const nums = [...new Set([1, t, c - 1, c, c + 1].filter((n) => n >= 1 && n <= t))].sort((a, b) => a - b)
  const out = []
  nums.forEach((n, i) => {
    if (i > 0 && n - nums[i - 1] > 1) out.push('…')
    out.push(n)
  })
  return out
})
</script>

<template>
  <nav class="pager" aria-label="Halaman">
    <button class="btn btn-ghost btn-sm" :disabled="page <= 1" aria-label="Halaman sebelumnya" @click="emit('change', page - 1)">
      <Icon name="left" :size="16" />
    </button>

    <template v-for="(it, i) in items" :key="i">
      <span v-if="it === '…'" class="gap">…</span>
      <button
        v-else
        class="btn btn-sm num"
        :class="it === page ? 'btn-primary' : 'btn-ghost'"
        :aria-current="it === page ? 'page' : undefined"
        @click="it !== page && emit('change', it)"
      >
        {{ it }}
      </button>
    </template>

    <button class="btn btn-ghost btn-sm" :disabled="page >= totalPages" aria-label="Halaman berikutnya" @click="emit('change', page + 1)">
      <Icon name="right" :size="16" />
    </button>
  </nav>
</template>

<style scoped>
.pager {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: center;
  gap: 0.35rem;
  margin: 1.75rem 0 2.5rem;
}
.num { min-width: 2.2rem; }
.gap { padding: 0 0.25rem; color: var(--muted); }
</style>
