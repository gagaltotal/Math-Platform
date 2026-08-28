// Middleware khusus halaman admin. Sama seperti auth.ts, ini lapisan UX;
// backend tetap menolak request non-admin lewat middleware.RequireRole
// terlepas dari apa yang ditampilkan frontend.
export default defineNuxtRouteMiddleware(async (to) => {
  const { isAuthenticated, isAdmin, initialized, refreshSession } = useAuth()

  if (!initialized.value && import.meta.client) {
    await refreshSession()
  }

  if (!isAuthenticated.value) {
    return navigateTo(`/login?redirect=${encodeURIComponent(to.fullPath)}`)
  }
  if (!isAdmin.value) {
    return navigateTo('/dashboard')
  }
})
