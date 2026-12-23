import { create } from 'zustand'
import { authApi, meApi } from '@/shared/api/endpoints'
import { getToken, setToken } from '@/shared/api/token'
import { queryClient } from '@/app/queryClient'
import { useUiStore } from '@/app/store/ui'
import type { User } from '@/shared/api/types'

async function syncAppearanceFromServer(): Promise<void> {
  try {
    const settings = await meApi.getSettings()
    useUiStore.getState().hydrateAppearance(settings.theme, settings.palette)
  } catch {
    void 0
  }
}

async function clearUserSessionCaches(): Promise<void> {
  await queryClient.cancelQueries()
  queryClient.clear()
  const ui = useUiStore.getState()
  ui.selectNode(null, null)
  ui.setSearchFiltersOpen(false)
}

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
      await clearUserSessionCaches()
      set({ user: null, status: 'anonymous' })
      return
    }
    set({ status: 'loading' })
    try {
      const user = await meApi.getMe()
      set({ user, status: 'authenticated' })
      void syncAppearanceFromServer()
    } catch {
      setToken(null)
      await clearUserSessionCaches()
      set({ user: null, status: 'anonymous' })
    }
  },
  login: async (username, password) => {
    const res = await authApi.login({ username, password })
    await clearUserSessionCaches()
    setToken(res.token)
    set({ user: res.user, status: 'authenticated' })
    void syncAppearanceFromServer()
  },
  register: async (values) => {
    const res = await authApi.register(values)
    await clearUserSessionCaches()
    setToken(res.token)
    set({ user: res.user, status: 'authenticated' })
    void syncAppearanceFromServer()
  },
  logout: async () => {
    try {
      await authApi.logout()
    } catch {
      void 0
    }
    setToken(null)
    await clearUserSessionCaches()
    set({ user: null, status: 'anonymous' })
  },
  setUser: (user) => set({ user }),
}))