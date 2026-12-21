import { create } from 'zustand'
import { authApi, meApi } from '@/shared/api/endpoints'
import { getToken, setToken } from '@/shared/api/token'
import type { User } from '@/shared/api/types'

interface AuthState {
  user: User | null
  status: 'idle' | 'loading' | 'authenticated' | 'anonymous'
  bootstrap: () => Promise<void>
  login: (username: string, password: string) => Promise<void>
  register: (values: { username: string; password: string; first_name?: string | null; second_name?: string | null }) => Promise<void>
  logout: () => Promise<void>
  setUser: (user: User) => void
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  status: 'idle',
  bootstrap: async () => {
    if (!getToken()) {
      set({ status: 'anonymous' })
      return
    }
    set({ status: 'loading' })
    try {
      const user = await meApi.getMe()
      set({ user, status: 'authenticated' })
    } catch {
      setToken(null)
      set({ user: null, status: 'anonymous' })
    }
  },
  login: async (username, password) => {
    const res = await authApi.login({ username, password })
    setToken(res.token)
    set({ user: res.user, status: 'authenticated' })
  },
  register: async (values) => {
    const res = await authApi.register(values)
    setToken(res.token)
    set({ user: res.user, status: 'authenticated' })
  },
  logout: async () => {
    try {
      await authApi.logout()
    } catch {
      void 0
    }
    setToken(null)
    set({ user: null, status: 'anonymous' })
  },
  setUser: (user) => set({ user }),
}))