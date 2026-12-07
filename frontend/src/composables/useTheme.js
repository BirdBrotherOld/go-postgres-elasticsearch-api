import { ref } from 'vue'

const isDark = ref(false)

function apply() {
  document.documentElement.dataset.theme = isDark.value ? 'dark' : 'light'
}

export function useTheme() {
  // Dipanggil sekali di awal: pakai pilihan tersimpan, kalau belum ada ikuti sistem
  function init() {
    let saved = null
    try { saved = localStorage.getItem('theme') } catch { /* storage tidak tersedia */ }
    isDark.value = saved
      ? saved === 'dark'
      : window.matchMedia('(prefers-color-scheme: dark)').matches
    apply()
  }

  function toggle() {
    isDark.value = !isDark.value
    try { localStorage.setItem('theme', isDark.value ? 'dark' : 'light') } catch { /* abaikan */ }
    apply()
  }

  return { isDark, init, toggle }
}
