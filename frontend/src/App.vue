<script setup>
import { ref, onMounted } from 'vue'
import ProductForm from './components/ProductForm.vue'
import {
  listProducts, searchProducts, createProduct, updateProduct, deleteProduct,
} from './api/products'

const q = ref('')
const minPrice = ref('')
const maxPrice = ref('')
const results = ref([])
const total = ref(0)
const loading = ref(false)
const error = ref('')
const editing = ref(null)

const page = ref(1)
const totalPages = ref(1)
const isSearching = ref(false)

async function loadList(p = 1) {
  loading.value = true
  error.value = ''
  try {
    const data = await listProducts({ page: p, limit: 10 })
    if (data.results.length === 0 && p > 1) return loadList(p - 1)
    results.value = data.results
    total.value = data.total
    totalPages.value = data.total_pages
    page.value = data.page
    isSearching.value = false
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

async function search() {
  if (!q.value.trim()) return loadList(1)
  loading.value = true
  error.value = ''
  try {
    const data = await searchProducts({
      q: q.value, minPrice: minPrice.value, maxPrice: maxPrice.value,
    })
    results.value = data.results ?? []
    total.value = data.total
    isSearching.value = true
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

async function refresh() {
  if (isSearching.value) await search()
  else await loadList(page.value)
}

function resetSearch() {
  q.value = ''
  minPrice.value = ''
  maxPrice.value = ''
  loadList(1)
}

async function save(payload) {
  error.value = ''
  try {
    if (editing.value) {
      await updateProduct(editing.value.id, payload)
      editing.value = null
    } else {
      await createProduct(payload)
    }
    await refresh()
  } catch (e) {
    error.value = e.message
  }
}

async function remove(p) {
  if (!confirm(`Hapus "${p.name}"?`)) return
  try {
    await deleteProduct(p.id)
    await refresh()
  } catch (e) {
    error.value = e.message
  }
}

const rupiah = (n) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n)

onMounted(() => loadList(1))
</script>

<template>
  <main class="container">
    <h1>Katalog Produk</h1>

    <form class="card row" @submit.prevent="search">
      <input v-model="q" placeholder="Cari produk (toleran typo)..." />
      <input v-model="minPrice" type="number" min="0" placeholder="Harga min" />
      <input v-model="maxPrice" type="number" min="0" placeholder="Harga max" />
      <button :disabled="loading">{{ loading ? 'Memuat...' : 'Cari' }}</button>
      <button type="button" @click="resetSearch">Reset</button>
    </form>

    <p v-if="error" class="error">{{ error }}</p>

    <ProductForm :product="editing" @save="save" @cancel="editing = null" />

    <p v-if="total">{{ isSearching ? 'Ditemukan' : 'Total' }} {{ total }} produk</p>

    <ul class="list">
      <li v-for="p in results" :key="p.id" class="card">
        <div>
          <strong>{{ p.name }}</strong>
          <small>{{ rupiah(p.price) }}</small>
          <p>{{ p.description }}</p>
        </div>
        <div class="row">
          <button @click="editing = p">Edit</button>
          <button class="danger" @click="remove(p)">Hapus</button>
        </div>
      </li>
    </ul>

    <div v-if="!isSearching && totalPages > 1" class="row pager">
      <button :disabled="page <= 1" @click="loadList(page - 1)">‹ Sebelumnya</button>
      <span>Halaman {{ page }} / {{ totalPages }}</span>
      <button :disabled="page >= totalPages" @click="loadList(page + 1)">Berikutnya ›</button>
    </div>
  </main>
</template>

<style>
body { font-family: system-ui, sans-serif; background: #f5f6f8; margin: 0; }
.container { max-width: 760px; margin: 2rem auto; padding: 0 1rem; }
.card { background: #fff; border-radius: 8px; padding: 1rem; margin-bottom: 1rem;
        display: flex; flex-direction: column; gap: .5rem; }
.row { display: flex; gap: .5rem; flex-direction: row; }
.row input { flex: 1; }
.list { list-style: none; padding: 0; }
.list .card { flex-direction: row; justify-content: space-between; }
.list small { margin-left: .5rem; color: #555; }
input, textarea { padding: .5rem; border: 1px solid #ccc; border-radius: 6px; }
button { padding: .5rem 1rem; border: 0; border-radius: 6px; background: #42b883; color: #fff; cursor: pointer; }
button.danger { background: #d9534f; }
button:disabled { opacity: .5; cursor: not-allowed; }
.error { color: #d9534f; }
.pager { justify-content: center; align-items: center; }
</style>