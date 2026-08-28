// useAuth adalah satu-satunya sumber kebenaran untuk status login di
// seluruh aplikasi. Access token SENGAJA hanya disimpan di memori (lewat
// useState, bukan localStorage/sessionStorage) — ini mengurangi dampak XSS,
// karena skrip jahat yang berhasil jalan tidak bisa mencuri token lewat
// storage API browser. Sesi tetap "diingat" antar reload lewat refresh
// token httpOnly cookie yang sama sekali tidak bisa diakses JavaScript.

export interface AuthUser {
  id: number
  name: string
  email: string
  role: 'student' | 'admin'
  avatar_url?: string | null
}

interface AuthResponse {
  success: boolean
  message?: string
  data: { access_token: string; user: AuthUser }
}

export function useAuth() {
  const user = useState<AuthUser | null>('auth:user', () => null)
  const accessToken = useState<string | null>('auth:accessToken', () => null)
  const initialized = useState<boolean>('auth:initialized', () => false)

  const isAuthenticated = computed(() => !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  const config = useRuntimeConfig()

  function setSession(token: string, u: AuthUser) {
    accessToken.value = token
    user.value = u
  }

  function clearSession() {
    accessToken.value = null
    user.value = null
  }

  async function login(email: string, password: string) {
    const res = await $fetch<AuthResponse>('/auth/login', {
      method: 'POST',
      baseURL: config.public.apiBase,
      credentials: 'include',
      body: { email, password },
    })
    setSession(res.data.access_token, res.data.user)
    initialized.value = true
    return res
  }

  async function register(name: string, email: string, password: string) {
    return await $fetch('/auth/register', {
      method: 'POST',
      baseURL: config.public.apiBase,
      body: { name, email, password },
    })
  }

  async function logout() {
    try {
      await $fetch('/auth/logout', {
        method: 'POST',
        baseURL: config.public.apiBase,
        credentials: 'include',
      })
    } finally {
      clearSession()
    }
  }

  // refreshSession dipanggil sekali saat aplikasi start (lewat plugin) untuk
  // memulihkan sesi dari refresh token cookie tanpa perlu login ulang.
  // Kegagalan di sini SELALU diam-diam (user dianggap belum login) — tidak
  // pernah menampilkan error ke user hanya karena mereka memang belum login.
  async function refreshSession(): Promise<boolean> {
    try {
      const res = await $fetch<AuthResponse>('/auth/refresh', {
        method: 'POST',
        baseURL: config.public.apiBase,
        credentials: 'include',
      })
      setSession(res.data.access_token, res.data.user)
      return true
    } catch {
      clearSession()
      return false
    } finally {
      initialized.value = true
    }
  }

  return {
    user,
    accessToken,
    isAuthenticated,
    isAdmin,
    initialized,
    setSession,
    clearSession,
    login,
    register,
    logout,
    refreshSession,
  }
}
