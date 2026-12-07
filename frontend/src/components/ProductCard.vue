<script setup>
import { computed } from 'vue'
import Icon from './Icon.vue'
import { rupiah } from '../utils/format'

const props = defineProps({ product: { type: Object, required: true } })
const emit = defineEmits(['edit', 'remove'])

const initial = computed(() => (props.product.name || '?').trim().charAt(0).toUpperCase())
// Warna avatar berbeda per produk, tetap enak dilihat di mode terang maupun gelap
const hue = computed(() => ((props.product.id ?? (props.product.name || '').length) * 47) % 360)
</script>

<template>
  <article class="card item">
    <div class="head">
      <div class="avatar" :style="{ '--hue': hue }" aria-hidden="true">{{ initial }}</div>
      <div class="titles">
        <h3 :title="product.name">{{ product.name }}</h3>
        <span class="price">{{ rupiah(product.price) }}</span>
      </div>
    </div>

    <p class="desc" :class="{ empty: !product.description }">
      {{ product.description || 'Tanpa deskripsi' }}
    </p>

    <div class="actions">
      <button type="button" class="btn btn-ghost btn-sm" @click="emit('edit', product)">
        <Icon name="edit" :size="15" /> Edit
      </button>
      <button type="button" class="btn btn-ghost btn-sm danger" @click="emit('remove', product)">
        <Icon name="trash" :size="15" /> Hapus
      </button>
    </div>
  </article>
</template>

<style scoped>
.item {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 1rem;
  transition: transform 0.15s, box-shadow 0.15s;
}
.item:hover { transform: translateY(-2px); }

.head { display: flex; align-items: center; gap: 0.75rem; min-width: 0; }
.avatar {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  font-weight: 700;
  font-size: 1.1rem;
  background: hsl(var(--hue) 70% 50% / 0.15);
  color: hsl(var(--hue) 70% 45%);
}
.titles { min-width: 0; display: flex; flex-direction: column; }
.titles h3 {
  font-size: 1rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.price { font-weight: 700; color: var(--primary); }

.desc {
  flex: 1;
  color: var(--muted);
  font-size: 0.925rem;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.desc.empty { font-style: italic; opacity: 0.7; }

.actions { display: flex; gap: 0.5rem; }
</style>
