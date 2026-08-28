// Middleware halaman yang WAJIB login. Dipasang lewat
// definePageMeta({ middleware: 'auth' }) di halaman terkait. Ini hanya
// gating di sisi UX (agar user tidak melihat halaman kosong) — otorisasi
// SESUNGGUHNYA tetap selalu ditegakkan backend di setiap endpoint.
export default defineNuxtRouteMiddleware(async (to) => {
  const { isAuthenticated, initialized, refreshSession } = useAuth()

  if (!initialized.value && import.meta.client) {
    await refreshSession()
  }

  if (!isAuthenticated.value) {
    return navigateTo(`/login?redirect=${encodeURIComponent(to.fullPath)}`)
  }
})
