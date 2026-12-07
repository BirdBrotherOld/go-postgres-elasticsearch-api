<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import Icon from './components/Icon.vue'
import Modal from './components/Modal.vue'
import Pagination from './components/Pagination.vue'
import ProductCard from './components/ProductCard.vue'
import ProductForm from './components/ProductForm.vue'
import ToastHost from './components/ToastHost.vue'
import { useToast } from './composables/useToast'
import {
  listProducts, searchProducts, createProduct, updateProduct, deleteProduct,
} from './api/products'

const PAGE_SIZE = 12
const { push } = useToast()

// Filter
const q = ref('')
const minPrice = ref('')
const maxPrice = ref('')

// Data
const products = ref([])
const total = ref(0)
const page = ref(1)
const totalPages = ref(1)
const loading = ref(false)
const error = ref('')
const shownQuery = ref('') // kata kunci yang sedang ditampilkan hasilnya ('' = daftar biasa)

// Form tambah / ubah
const formOpen = ref(false)
const editing = ref(null)
const saving = ref(false)
const formError = ref('')

// Konfirmasi hapus
const toDelete = ref(null)
const deleting = ref(false)

const isSet = (v) => v !== '' && v !== null && v !== undefined
const hasKeyword = computed(() => q.value.trim() !== '')
const hasFilter = computed(() => hasKeyword.value || isSet(minPrice.value) || isSet(maxPrice.value))
// Backend hanya memakai filter harga di endpoint /search (yang butuh kata kunci)
const priceIgnored = computed(() => !hasKeyword.value && (isSet(minPrice.value) || isSet(maxPrice.value)))

const meta = computed(() =>
  shownQuery.value
    ? `${total.value} hasil untuk “${shownQuery.value}”`
    : `${total.value} produk`
)

let ctrl = null // untuk membatalkan request lama

async function load(p = 1) {
  if (hasKeyword.value && isSet(minPrice.value) && isSet(maxPrice.value)
      && Number(minPrice.value) > Number(maxPrice.value)) {
    error.value = 'Harga min tidak boleh lebih besar dari harga max'
    return
  }

  ctrl?.abort()
  const mine = (ctrl = new AbortController())
  loading.value = true
  error.value = ''

  try {
    const keyword = q.value.trim()
    const data = keyword
      ? await searchProducts({
          q: keyword, minPrice: minPrice.value, maxPrice: maxPrice.value,
          page: p, limit: PAGE_SIZE, signal: mine.signal,
        })
      : await listProducts({ page: p, limit: PAGE_SIZE, signal: mine.signal })

    // Halaman terakhir kosong (mis. setelah menghapus item terakhir): mundur satu halaman
    if ((data.results ?? []).length === 0 && p > 1) return load(p - 1)

    products.value = data.results ?? []
    total.value = data.total ?? 0
    page.value = data.page ?? p
    totalPages.value = Math.max(data.total_pages ?? 1, 1)
    shownQuery.value = keyword
  } catch (e) {
    if (e.name === 'AbortError') return
    error.value = e.message
  } finally {
    if (ctrl === mine) loading.value = false
  }
}

// Cari otomatis 350 ms setelah user berhenti mengetik
let timer = null
watch(
  () => [q.value.trim(), hasKeyword.value ? minPrice.value : '', hasKeyword.value ? maxPrice.value : ''].join('|'),
  () => {
    clearTimeout(timer)
    timer = setTimeout(() => load(1), 350)
  }
)

function submitSearch() {
  clearTimeout(timer)
  load(1)
}

function resetFilters() {
  q.value = ''
  minPrice.value = ''
  maxPrice.value = ''
}

function goToPage(p) {
  load(p)
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

// Tambah / ubah
function openCreate() {
  editing.value = null
  formError.value = ''
  formOpen.value = true
}

function openEdit(p) {
  editing.value = p
  formError.value = ''
  formOpen.value = true
}

function closeForm() {
  if (saving.value) return
  formOpen.value = false
}

async function save(payload) {
  saving.value = true
  formError.value = ''
  try {
    if (editing.value) {
      await updateProduct(editing.value.id, payload)
      push('Produk diperbarui')
    } else {
      await createProduct(payload)
      push('Produk ditambahkan')
    }
    formOpen.value = false
    await load(page.value)
  } catch (e) {
    formError.value = e.message // ditampilkan di dalam modal
  } finally {
    saving.value = false
  }
}

// Hapus
function askDelete(p) {
  toDelete.value = p
}

function cancelDelete() {
  if (!deleting.value) toDelete.value = null
}

async function confirmDelete() {
  const p = toDelete.value
  deleting.value = true
  try {
    await deleteProduct(p.id)
    toDelete.value = null
    push(`“${p.name}” dihapus`)
    await load(page.value)
  } catch (e) {
    toDelete.value = null
    push(e.message, 'error')
  } finally {
    deleting.value = false
  }
}

onMounted(() => load(1))
onBeforeUnmount(() => {
  clearTimeout(timer)
  ctrl?.abort()
})
</script>

<template>
  <header class="topbar">
    <div class="container topbar-inner">
      <div>
        <h1>Katalog Produk</h1>
        <p class="subtitle">Kelola produk dan cari dengan cepat</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">
        <Icon name="plus" :size="18" /> Tambah produk
      </button>
    </div>
  </header>

  <main class="container">
    <form class="toolbar card" role="search" @submit.prevent="submitSearch">
      <div class="search-box">
        <Icon name="search" :size="18" />
        <input
          v-model="q"
          class="input"
          type="search"
          placeholder="Cari produk (toleran typo)…"
          aria-label="Kata kunci"
        />
      </div>
      <input v-model="minPrice" class="input price" type="number" min="0" placeholder="Harga min" aria-label="Harga minimum" />
      <input v-model="maxPrice" class="input price" type="number" min="0" placeholder="Harga max" aria-label="Harga maksimum" />
      <button v-if="hasFilter" type="button" class="btn btn-ghost" @click="resetFilters">Reset</button>
    </form>

    <p v-if="priceIgnored" class="note">Filter harga berlaku saat kamu mengetik kata kunci pencarian.</p>

    <div v-if="error" class="alert" role="alert">
      <Icon name="alert" :size="18" />
      <span>{{ error }}</span>
      <button class="btn btn-ghost btn-sm" @click="load(page)">Coba lagi</button>
    </div>

    <p v-if="!error && (products.length || shownQuery)" class="meta" aria-live="polite">{{ meta }}</p>

    <!-- Memuat pertama kali -->
    <section v-if="loading && !products.length" class="grid" aria-busy="true">
      <div v-for="n in 6" :key="n" class="card skeleton" />
    </section>

    <!-- Daftar produk -->
    <section v-else-if="products.length" class="grid" :class="{ dim: loading }">
      <ProductCard
        v-for="p in products"
        :key="p.id"
        :product="p"
        @edit="openEdit"
        @remove="askDelete"
      />
    </section>

    <!-- Kosong -->
    <div v-else-if="!error && !loading" class="empty card">
      <Icon name="box" :size="40" />
      <template v-if="shownQuery">
        <h2>Tidak ada hasil untuk “{{ shownQuery }}”</h2>
        <p>Coba kata kunci lain atau longgarkan filter harga.</p>
        <button class="btn btn-ghost" @click="resetFilters">Hapus pencarian</button>
      </template>
      <template v-else>
        <h2>Belum ada produk</h2>
        <p>Mulai dengan menambahkan produk pertamamu.</p>
        <button class="btn btn-primary" @click="openCreate">
          <Icon name="plus" :size="18" /> Tambah produk
        </button>
      </template>
    </div>

    <Pagination v-if="totalPages > 1" :page="page" :total-pages="totalPages" @change="goToPage" />
  </main>

  <!-- Modal tambah / ubah -->
  <Modal :open="formOpen" :title="editing ? 'Edit produk' : 'Tambah produk'" @close="closeForm">
    <ProductForm
      v-if="formOpen"
      :product="editing"
      :saving="saving"
      :error="formError"
      @save="save"
      @cancel="closeForm"
    />
  </Modal>

  <!-- Modal konfirmasi hapus -->
  <Modal :open="!!toDelete" title="Hapus produk?" @close="cancelDelete">
    <p v-if="toDelete" class="confirm-text">
      “<strong>{{ toDelete.name }}</strong>” akan dihapus permanen dan tidak bisa dikembalikan.
    </p>
    <div class="confirm-actions">
      <button class="btn btn-ghost" :disabled="deleting" @click="cancelDelete">Batal</button>
      <button class="btn btn-danger" :disabled="deleting" @click="confirmDelete">
        {{ deleting ? 'Menghapus…' : 'Ya, hapus' }}
      </button>
    </div>
  </Modal>

  <ToastHost />
</template>

<style scoped>
.topbar {
  background: var(--surface);
  border-bottom: 1px solid var(--border);
  margin-bottom: 1.5rem;
}
.topbar-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding-top: 1.25rem;
  padding-bottom: 1.25rem;
}
.topbar h1 { font-size: 1.5rem; }
.subtitle { color: var(--muted); font-size: 0.925rem; }

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  padding: 0.75rem;
  margin-bottom: 0.75rem;
}
.search-box { position: relative; flex: 1 1 260px; }
.search-box svg {
  position: absolute;
  left: 0.8rem;
  top: 50%;
  transform: translateY(-50%);
  color: var(--muted);
  pointer-events: none;
}
.search-box .input { padding-left: 2.5rem; }
.price { flex: 0 1 150px; width: auto; }

.note { color: var(--muted); font-size: 0.875rem; margin-bottom: 0.75rem; }

.alert {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.75rem 1rem;
  margin-bottom: 1rem;
  border-radius: 10px;
  background: var(--danger-soft);
  color: var(--danger);
}
.alert span { flex: 1; }

.meta { color: var(--muted); font-size: 0.9rem; margin: 0.25rem 0 0.75rem; }

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 1rem;
  transition: opacity 0.15s;
}
.grid.dim { opacity: 0.55; pointer-events: none; }

.skeleton {
  height: 170px;
  background: linear-gradient(90deg, var(--surface) 25%, var(--hover) 50%, var(--surface) 75%);
  background-size: 200% 100%;
  animation: shimmer 1.2s infinite;
}
@keyframes shimmer {
  from { background-position: 200% 0; }
  to { background-position: -200% 0; }
}

.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.6rem;
  padding: 3rem 1rem;
  text-align: center;
  color: var(--muted);
}
.empty h2 { color: var(--text); font-size: 1.15rem; }

.confirm-text { color: var(--muted); margin-bottom: 1.25rem; }
.confirm-text strong { color: var(--text); }
.confirm-actions { display: flex; justify-content: flex-end; gap: 0.5rem; }

@media (max-width: 560px) {
  .topbar-inner { flex-direction: column; align-items: stretch; }
  .price { flex: 1 1 45%; }
}
</style>
