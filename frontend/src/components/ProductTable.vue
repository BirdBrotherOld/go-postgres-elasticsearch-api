<script setup>
import Icon from './Icon.vue'
import { rupiah, hueFor } from '../utils/format'

defineProps({ products: { type: Array, required: true } })
const emit = defineEmits(['edit', 'remove'])

const initial = (p) => (p.name || '?').trim().charAt(0).toUpperCase()
</script>

<template>
  <div class="wrap">
    <table class="table">
      <thead>
        <tr>
          <th>Produk</th>
          <th class="desc-col">Deskripsi</th>
          <th class="num">Harga</th>
          <th class="act"><span class="sr-only">Aksi</span></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="p in products" :key="p.id">
          <td>
            <div class="prod">
              <div class="avatar" :style="{ '--hue': hueFor(p) }" aria-hidden="true">{{ initial(p) }}</div>
              <div class="names">
                <strong :title="p.name">{{ p.name }}</strong>
                <span class="id">#{{ p.id }}</span>
              </div>
            </div>
          </td>
          <td class="desc-col">
            <p class="desc" :class="{ empty: !p.description }">{{ p.description || '—' }}</p>
          </td>
          <td class="num price">{{ rupiah(p.price) }}</td>
          <td class="act">
            <button
              type="button"
              class="btn btn-ghost btn-sm icon"
              :aria-label="`Edit ${p.name}`"
              title="Edit"
              @click="emit('edit', p)"
            >
              <Icon name="edit" :size="16" />
            </button>
            <button
              type="button"
              class="btn btn-ghost btn-sm icon danger"
              :aria-label="`Hapus ${p.name}`"
              title="Hapus"
              @click="emit('remove', p)"
            >
              <Icon name="trash" :size="16" />
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.wrap { overflow-x: auto; }
.table { width: 100%; border-collapse: collapse; }
.table th {
  padding: 0.6rem 0.75rem;
  border-bottom: 1px solid var(--border);
  color: var(--muted);
  font-size: 0.8rem;
  font-weight: 600;
  text-align: left;
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.table td { padding: 0.75rem; border-bottom: 1px solid var(--border); vertical-align: middle; }
.table tbody tr:last-child td { border-bottom: 0; }
.table tbody tr:hover { background: var(--hover); }

.num { text-align: right; white-space: nowrap; }
.price { font-weight: 700; }
.act { width: 1%; white-space: nowrap; text-align: right; }
.act .btn + .btn { margin-left: 0.35rem; }
.icon { padding: 0.4rem; }

.prod { display: flex; align-items: center; gap: 0.75rem; min-width: 0; }
.avatar {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 10px;
  font-weight: 700;
  background: hsl(var(--hue) 70% 50% / 0.15);
  color: hsl(var(--hue) 70% 45%);
}
.names { display: flex; flex-direction: column; min-width: 0; }
.names strong {
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.id { color: var(--muted); font-size: 0.78rem; }

.desc-col { width: 38%; }
.desc {
  color: var(--muted);
  font-size: 0.9rem;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

@media (max-width: 720px) {
  .desc-col { display: none; }
}
</style>
