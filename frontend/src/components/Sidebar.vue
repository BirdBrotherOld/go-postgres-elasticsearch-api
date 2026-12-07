<script setup>
import Icon from './Icon.vue'

defineProps({
  active: { type: String, default: 'ringkasan' },
  dark: Boolean,
})
const emit = defineEmits(['toggle-theme'])
</script>

<template>
  <aside class="sidebar">
    <div class="brand">
      <span class="logo"><Icon name="box" :size="20" /></span>
      <strong>Katalog Produk</strong>
    </div>

    <nav class="nav" aria-label="Navigasi utama">
      <a href="#ringkasan" :class="{ active: active === 'ringkasan' }" :aria-current="active === 'ringkasan' ? 'true' : undefined">
        <Icon name="grid" /> <span>Ringkasan</span>
      </a>
      <a href="#produk" :class="{ active: active === 'produk' }" :aria-current="active === 'produk' ? 'true' : undefined">
        <Icon name="tag" /> <span>Produk</span>
      </a>
    </nav>

    <button type="button" class="theme" @click="emit('toggle-theme')">
      <Icon :name="dark ? 'sun' : 'moon'" />
      <span>{{ dark ? 'Mode terang' : 'Mode gelap' }}</span>
    </button>
  </aside>
</template>

<style scoped>
.sidebar {
  position: sticky;
  top: 0;
  height: 100vh;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  padding: 1.25rem 1rem;
  background: var(--surface);
  border-right: 1px solid var(--border);
}

.brand { display: flex; align-items: center; gap: 0.65rem; padding: 0 0.5rem; }
.logo {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: var(--primary);
  color: #fff;
}

.nav { display: flex; flex-direction: column; gap: 0.25rem; flex: 1; }
.nav a, .theme {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.6rem 0.75rem;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--muted);
  font: inherit;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  text-align: left;
}
.nav a:hover, .theme:hover { background: var(--hover); color: var(--text); }
.nav a.active { background: color-mix(in srgb, var(--primary) 12%, transparent); color: var(--primary); }
.nav a:focus-visible, .theme:focus-visible { outline: 2px solid var(--primary); outline-offset: 2px; }

/* Layar sempit: sidebar menjadi bilah atas */
@media (max-width: 860px) {
  .sidebar {
    height: auto;
    flex-direction: row;
    align-items: center;
    gap: 0.75rem;
    padding: 0.6rem 1rem;
    border-right: 0;
    border-bottom: 1px solid var(--border);
    z-index: 10;
  }
  .brand strong { display: none; }
  .nav { flex-direction: row; justify-content: flex-start; }
  .theme span { display: none; }
}
</style>
