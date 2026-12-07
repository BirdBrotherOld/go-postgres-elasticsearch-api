import { ref } from 'vue'

// State di level modul, jadi semua komponen berbagi daftar toast yang sama.
const toasts = ref([])
let nextId = 0

export function useToast() {
  function dismiss(id) {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  function push(message, type = 'success', ms = 3500) {
    const id = ++nextId
    toasts.value.push({ id, message, type })
    setTimeout(() => dismiss(id), ms)
  }

  return { toasts, push, dismiss }
}
