// Plugin ini berjalan sekali di client saat aplikasi dimuat: mencoba
// memulihkan sesi lewat refresh token httpOnly cookie sebelum halaman
// pertama selesai dirender, supaya navbar & halaman ter-gate langsung
// menampilkan status login yang benar tanpa "kedipan" flash-of-guest.
export default defineNuxtPlugin(async () => {
  const { initialized, refreshSession } = useAuth()
  if (!initialized.value) {
    await refreshSession()
  }
})
