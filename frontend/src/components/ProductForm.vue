<script setup>
import { reactive, watch } from 'vue'

const props = defineProps({ product: Object })
const emit = defineEmits(['save', 'cancel'])

const form = reactive({ name: '', description: '', price: 0 })

watch(
  () => props.product,
  (p) => {
    form.name = p?.name ?? ''
    form.description = p?.description ?? ''
    form.price = p?.price ?? 0
  },
  { immediate: true }
)

function submit() {
  emit('save', {
    name: form.name,
    description: form.description,
    price: Number(form.price), // backend butuh integer
  })
}
</script>

<template>
  <form class="card" @submit.prevent="submit">
    <h3>{{ product ? 'Edit Produk' : 'Tambah Produk' }}</h3>
    <input v-model="form.name" placeholder="Nama" required />
    <textarea v-model="form.description" placeholder="Deskripsi" />
    <input v-model="form.price" type="number" min="0" placeholder="Harga" required />
    <div class="row">
      <button type="submit">Simpan</button>
      <button v-if="product" type="button" @click="emit('cancel')">Batal</button>
    </div>
  </form>
</template>