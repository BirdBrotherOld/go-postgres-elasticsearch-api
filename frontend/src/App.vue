<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import Icon from './components/Icon.vue'
import Modal from './components/Modal.vue'
import Pagination from './components/Pagination.vue'
import PriceChart from './components/PriceChart.vue'
import ProductForm from './components/ProductForm.vue'
import ProductTable from './components/ProductTable.vue'
import Sidebar from './components/Sidebar.vue'
import StatCard from './components/StatCard.vue'
import ToastHost from './components/ToastHost.vue'
import { useTheme } from './composables/useTheme'
import { useToast } from './composables/useToast'
import { rupiah, number } from './utils/format'
import {
  listProducts, searchProducts, getStats, createProduct, updateProduct, deleteProduct,
} from './api/products'

const PAGE_SIZE = 10
const { push } = useToast()
const { isDark, init: initTheme, toggle: toggleTheme } = useTheme()
initTheme()

// ---------- Statistik ----------
const stats = ref(null)
const statsLoading = ref(false)
const statsError = ref('')

async function loadStats() {
  statsLoading.value = true
  statsError.value = ''
  try {
    stats.value = await getStats()
  } catch (e) {
    statsError.value = e.message
  } finally {
    statsLoading.value = false
  }
}

const hasProducts = computed(() => (stats.value?.total ?? 0) > 0)

// ---------- Filter & daftar ----------
const q = ref('')
const minPrice = ref('')
const maxPrice = ref('')

const products = ref([])
const total = ref(0)
const page = ref(1)
const totalPages = ref(1)
const loading = ref(false)
const error = ref('')
const shownQuery = ref('') // kata kunci yang sedang ditampilkan hasilnya ('' = daftar biasa)

const isSet = (v) => v !== '' && v !== null && v !== undefined
const hasKeyword = computed(() => q.value.trim() !== '')
const hasFilter = computed(() => hasKeyword.value || isSet(minPrice.value) || isSet(maxPrice.value))
// Backend hanya memakai filter harga di endpoint /search (yang butuh kata kunci)
const priceIgnored = computed(() => !hasKeyword.value && (isSet(minPrice.value) || isSet(maxPrice.value)))

const meta = computed(() =>
  shownQuery.value
    ? `${number(total.value)} hasil untuk “${shownQuery.value}”`
    : `${number(total.value)} produk`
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
  document.getElementById('produk')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

// Setelah data berubah: muat ulang daftar dan statistik
async function refreshAll() {
  loadStats()
  await load(page.value)
}

// ---------- Tambah / ubah ----------
const formOpen = ref(false)
const editing = ref(null)
const saving = ref(false)
const formError = ref('')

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
    await refreshAll()
  } catch (e) {
    formError.value = e.message // ditampilkan di dalam modal
  } finally {
    saving.value = false
  }
}

// ---------- Hapus ----------
const toDelete = ref(null)
const deleting = ref(false)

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
    await refreshAll()
  } catch (e) {
    toDelete.value = null
    push(e.message, 'error')
  } finally {
    deleting.value = false
  }
}

// ---------- Sorotan menu sidebar sesuai bagian yang sedang terlihat ----------
const activeSection = ref('ringkasan')
const secRingkasan = ref(null)
const secProduk = ref(null)
let observer = null

onMounted(() => {
  loadStats()
  load(1)

  observer = new IntersectionObserver(
    (entries) => {
      for (const e of entries) if (e.isIntersecting) activeSection.value = e.target.id
    },
    { rootMargin: '-30% 0px -60% 0px' }
  )
  for (const el of [secRingkasan.value, secProduk.value]) if (el) observer.observe(el)
})

onBeforeUnmount(() => {
  clearTimeout(timer)
  ctrl?.abort()
  observer?.disconnect()
})
</script>

<template>
  <div class="shell">
    <Sidebar :active="activeSection" :dark="isDark" @toggle-theme="toggleTheme" />

    <div class="content">
      <header class="page-head">
        <div>
          <h1>Dashboard</h1>
          <p class="muted">Ringkasan katalog dan pengelolaan produk</p>
        </div>
        <button class="btn btn-primary" @click="openCreate">
          <Icon name="plus" :size="18" /> Tambah produk
        </button>
      </header>

      <!-- Ringkasan -->
      <section id="ringkasan" ref="secRingkasan" class="section" aria-label="Ringkasan">
        <div v-if="statsError" class="alert" role="alert">
          <Icon name="alert" :size="18" />
          <span>Statistik gagal dimuat: {{ statsError }}</span>
          <button class="btn btn-ghost btn-sm" @click="loadStats">Coba lagi</button>
        </div>

        <div class="stats">
          <StatCard
            label="Total produk"
            icon="box"
            :hue="245"
            :loading="statsLoading && !stats"
            :value="stats ? number(stats.total) : '—'"
          />
          <StatCard
            label="Harga rata-rata"
            icon="coins"
            :hue="200"
            :loading="statsLoading && !stats"
            :value="hasProducts ? rupiah(Math.round(stats.avg_price)) : '—'"
          />
          <StatCard
            label="Termahal"
            icon="up"
            :hue="150"
            :loading="statsLoading && !stats"
            :value="hasProducts ? rupiah(stats.max_price) : '—'"
            :sub="hasProducts ? stats.priciest_name : ''"
          />
          <StatCard
            label="Termurah"
            icon="down"
            :hue="25"
            :loading="statsLoading && !stats"
            :value="hasProducts ? rupiah(stats.min_price) : '—'"
            :sub="hasProducts ? stats.cheapest_name : ''"
          />
        </div>

        <div class="card pad">
          <div class="card-head">
            <h2>Sebaran harga</h2>
            <span class="muted">Jumlah produk per rentang harga</span>
          </div>
          <PriceChart :buckets="stats?.price_buckets ?? []" :loading="statsLoading && !stats" />
        </div>
      </section>

      <!-- Daftar produk -->
      <section id="produk" ref="secProduk" class="section" aria-label="Daftar produk">
        <div class="card pad">
          <div class="card-head">
            <h2>Daftar produk</h2>
            <span v-if="!error && (products.length || shownQuery)" class="muted" aria-live="polite">{{ meta }}</span>
          </div>

          <form class="toolbar" role="search" @submit.prevent="submitSearch">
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

          <!-- Memuat pertama kali -->
          <div v-if="loading && !products.length" class="skel-rows" aria-busy="true">
            <div v-for="n in 5" :key="n" class="skel-row" />
          </div>

          <!-- Tabel -->
          <div v-else-if="products.length" :class="{ dim: loading }">
            <ProductTable :products="products" @edit="openEdit" @remove="askDelete" />
          </div>

          <!-- Kosong -->
          <div v-else-if="!error && !loading" class="empty">
            <Icon name="box" :size="40" />
            <template v-if="shownQuery">
              <h3>Tidak ada hasil untuk “{{ shownQuery }}”</h3>
              <p>Coba kata kunci lain atau longgarkan filter harga.</p>
              <button class="btn btn-ghost" @click="resetFilters">Hapus pencarian</button>
            </template>
            <template v-else>
              <h3>Belum ada produk</h3>
              <p>Mulai dengan menambahkan produk pertamamu.</p>
              <button class="btn btn-primary" @click="openCreate">
                <Icon name="plus" :size="18" /> Tambah produk
              </button>
            </template>
          </div>

          <Pagination v-if="totalPages > 1" :page="page" :total-pages="totalPages" @change="goToPage" />
        </div>
      </section>
    </div>
  </div>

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
.shell {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  min-height: 100vh;
}
.content { width: 100%; max-width: 1180px; padding: 1.5rem 2rem 2.5rem; }

.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}
.page-head h1 { font-size: 1.6rem; }

.section { margin-bottom: 1.5rem; scroll-margin-top: 1rem; }
.pad { padding: 1.1rem 1.25rem; }

.stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 1rem;
  margin-bottom: 1rem;
}

.toolbar { display: flex; flex-wrap: wrap; gap: 0.6rem; margin-bottom: 0.75rem; }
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

.dim { opacity: 0.55; pointer-events: none; transition: opacity 0.15s; }

.skel-rows { display: flex; flex-direction: column; gap: 0.6rem; }
.skel-row {
  height: 54px;
  border-radius: 10px;
  background: linear-gradient(90deg, var(--hover) 25%, var(--border) 50%, var(--hover) 75%);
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
  padding: 2.5rem 1rem;
  text-align: center;
  color: var(--muted);
}
.empty h3 { color: var(--text); font-size: 1.1rem; }

.confirm-text { color: var(--muted); margin-bottom: 1.25rem; }
.confirm-text strong { color: var(--text); }
.confirm-actions { display: flex; justify-content: flex-end; gap: 0.5rem; }

@media (max-width: 860px) {
  .shell { grid-template-columns: 1fr; }
  .content { padding: 1rem 1rem 2rem; }
}
@media (max-width: 560px) {
  .page-head { flex-direction: column; align-items: stretch; }
  .price { flex: 1 1 45%; }
}
</style>
