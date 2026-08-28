// useApi membungkus $fetch dengan: base URL backend, Authorization header
// otomatis dari sesi aktif, dan satu kali percobaan refresh token otomatis
// saat access token kedaluwarsa (401) sebelum akhirnya menyerah dan
// melempar error ke pemanggil.
export function useApi() {
  const config = useRuntimeConfig()
  const { accessToken, setSession, clearSession } = useAuth()

  async function request<T = any>(path: string, options: Record<string, any> = {}): Promise<T> {
    const exec = () =>
      $fetch<T>(path, {
        baseURL: config.public.apiBase,
        credentials: 'include',
        ...options,
        headers: {
          ...(options.headers || {}),
          ...(accessToken.value ? { Authorization: `Bearer ${accessToken.value}` } : {}),
        },
      })

    try {
      return await exec()
    } catch (err: any) {
      const status = err?.response?.status ?? err?.status
      if (status === 401 && accessToken.value) {
        const refreshed = await attemptRefresh()
        if (refreshed) return await exec()
      }
      throw err
    }
  }

  async function attemptRefresh(): Promise<boolean> {
    try {
      const res: any = await $fetch('/auth/refresh', {
        method: 'POST',
        baseURL: config.public.apiBase,
        credentials: 'include',
      })
      setSession(res.data.access_token, res.data.user)
      return true
    } catch {
      clearSession()
      return false
    }
  }

  return { request }
}
