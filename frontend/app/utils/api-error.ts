// Ekstraksi pesan error yang konsisten dari respons ofetch. Backend selalu
// mengembalikan bentuk { success:false, message: "..." } untuk error, jadi
// kita cukup baca err.data.message; fallback dipakai jika request gagal
// total (mis. server tidak terjangkau) sehingga tidak pernah ada body JSON.
export function getApiErrorMessage(err: any, fallback = 'Terjadi kesalahan, silakan coba lagi'): string {
  return err?.data?.message || fallback
}
