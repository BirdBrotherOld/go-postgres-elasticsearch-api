<script setup>
import Icon from './Icon.vue'
import { useToast } from '../composables/useToast'

const { toasts, dismiss } = useToast()
</script>

<template>
  <div class="toasts" role="status" aria-live="polite">
    <TransitionGroup name="toast">
      <div v-for="t in toasts" :key="t.id" class="toast" :class="t.type">
        <Icon :name="t.type === 'error' ? 'alert' : 'check'" :size="18" />
        <span>{{ t.message }}</span>
        <button type="button" class="x" aria-label="Tutup notifikasi" @click="dismiss(t.id)">
          <Icon name="x" :size="14" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toasts {
  position: fixed;
  right: 1rem;
  bottom: 1rem;
  z-index: 50;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  max-width: min(360px, calc(100vw - 2rem));
}
.toast {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.7rem 0.8rem;
  background: var(--surface);
  border: 1px solid var(--border);
  border-left: 4px solid #16a34a;
  border-radius: 10px;
  box-shadow: var(--shadow);
}
.toast.error { border-left-color: var(--danger); }
.toast svg:first-child { flex-shrink: 0; color: #16a34a; }
.toast.error svg:first-child { color: var(--danger); }
.toast span { flex: 1; font-size: 0.925rem; }
.x {
  display: grid;
  place-items: center;
  padding: 0.2rem;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--muted);
  cursor: pointer;
}
.x:hover { background: var(--hover); }

.toast-enter-active, .toast-leave-active { transition: all 0.2s ease; }
.toast-enter-from, .toast-leave-to { opacity: 0; transform: translateX(16px); }
</style>
