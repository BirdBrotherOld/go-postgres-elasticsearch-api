<script setup>
import { ref, watch, onMounted, nextTick } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  open: Boolean,
  title: String,
})
const emit = defineEmits(['close'])

// Memakai elemen <dialog> bawaan browser: fokus terkunci di dalam modal
// dan tombol Esc sudah ditangani untuk kita.
const dlg = ref(null)

onMounted(() => {
  if (props.open && dlg.value && !dlg.value.open) dlg.value.showModal()
})

watch(
  () => props.open,
  async (isOpen) => {
    await nextTick()
    const el = dlg.value
    if (!el) return
    if (isOpen && !el.open) el.showModal()
    if (!isOpen && el.open) el.close()
  }
)

// Klik di area gelap (di luar kotak) menutup modal
function onBackdropClick(e) {
  if (e.target === dlg.value) emit('close')
}
</script>

<template>
  <dialog ref="dlg" class="modal" @cancel.prevent="emit('close')" @click="onBackdropClick">
    <div class="modal-box">
      <header class="modal-head">
        <h2>{{ title }}</h2>
        <button type="button" class="btn btn-ghost btn-sm close" aria-label="Tutup" @click="emit('close')">
          <Icon name="x" :size="16" />
        </button>
      </header>
      <slot />
    </div>
  </dialog>
</template>

<style scoped>
.modal {
  width: 100%;
  max-width: min(520px, calc(100vw - 2rem));
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--text);
}
.modal::backdrop {
  background: rgba(10, 12, 24, 0.55);
  backdrop-filter: blur(2px);
}
.modal-box {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  padding: 1.25rem 1.25rem 1.5rem;
  animation: pop 0.16s ease-out;
}
.modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1rem;
}
.modal-head h2 { font-size: 1.15rem; }
.close { padding: 0.35rem; }

@keyframes pop {
  from { opacity: 0; transform: translateY(8px) scale(0.98); }
  to { opacity: 1; transform: none; }
}
</style>
