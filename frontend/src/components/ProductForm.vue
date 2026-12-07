<script setup>
import { reactive, ref, onMounted } from 'vue'
import { rupiah } from '../utils/format'

const props = defineProps({
  product: { type: Object, default: null }, // null = tambah baru
  saving: Boolean,
  error: { type: String, default: '' },
})
const emit = defineEmits(['save', 'cancel'])

// Form hanya dibuat saat modal terbuka (v-if di induk), jadi cukup isi nilai awal di sini.
const form = reactive({
  name: props.product?.name ?? '',
  description: props.product?.description ?? '',
  price: props.product?.price ?? 0,
})

const nameEl = ref(null)
onMounted(() => nameEl.value?.focus())

function submit() {
  emit('save', {
    name: form.name.trim(),
    description: form.description.trim(),
    price: Math.max(0, Math.trunc(Number(form.price) || 0)), // backend butuh integer
  })
}
</script>

<template>
  <form class="form" @submit.prevent="submit">
    <label class="field">
      <span>Nama produk</span>
      <input
        ref="nameEl"
        v-model="form.name"
        class="input"
        maxlength="120"
        required
        placeholder="Contoh: Laptop Asus ROG"
      />
    </label>

    <label class="field">
      <span>Deskripsi</span>
      <textarea
        v-model="form.description"
        class="input"
        rows="3"
        placeholder="Deskripsi singkat produk"
      />
    </label>

    <label class="field">
      <span>Harga (Rp)</span>
      <input v-model.number="form.price" class="input" type="number" min="0" step="1" required />
      <small class="hint">{{ rupiah(form.price) }}</small>
    </label>

    <p v-if="error" class="form-error" role="alert">{{ error }}</p>

    <div class="actions">
      <button type="button" class="btn btn-ghost" :disabled="saving" @click="emit('cancel')">Batal</button>
      <button type="submit" class="btn btn-primary" :disabled="saving">
        {{ saving ? 'Menyimpan…' : product ? 'Simpan perubahan' : 'Tambah produk' }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.form { display: flex; flex-direction: column; gap: 1rem; }
.field { display: flex; flex-direction: column; gap: 0.35rem; }
.field > span { font-size: 0.875rem; font-weight: 600; }
.hint { color: var(--muted); }
.form-error {
  padding: 0.6rem 0.8rem;
  border-radius: 10px;
  background: var(--danger-soft);
  color: var(--danger);
  font-size: 0.925rem;
}
.actions { display: flex; justify-content: flex-end; gap: 0.5rem; margin-top: 0.25rem; }
</style>
