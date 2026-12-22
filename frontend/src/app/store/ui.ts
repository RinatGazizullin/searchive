import { create } from 'zustand'
import type { ThemeType } from '@/shared/api/types'
import { normalizePaletteId, type PaletteId } from '@/app/theme'

export type ListDensity = 'comfortable' | 'compact'

let themeTransitionTimer: number | undefined

export function triggerThemeTransition() {
  if (typeof document === 'undefined' || typeof window === 'undefined') return
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const root = document.documentElement
  root.classList.add('theme-transitioning')
  if (themeTransitionTimer !== undefined) window.clearTimeout(themeTransitionTimer)
  themeTransitionTimer = window.setTimeout(() => {
    root.classList.remove('theme-transitioning')
    themeTransitionTimer = undefined
  }, 420)
}

function loadInitialPalette(): PaletteId {
  return normalizePaletteId(localStorage.getItem('searchive_palette'))
}

function loadInitialDensity(): ListDensity {
  return localStorage.getItem('searchive_density') === 'compact' ? 'compact' : 'comfortable'
}

interface UiState {
  theme: ThemeType
  palette: PaletteId
  density: ListDensity
  inspectorOpen: boolean
  searchFiltersOpen: boolean
  searchExact: boolean
  gambleBanSplash: { ball: number } | null
  selectedNodeId: number | null
  selectedProjectId: number | null
  setTheme: (theme: ThemeType) => void
  setPalette: (palette: PaletteId) => void
  hydrateAppearance: (theme: ThemeType, palette?: string | null) => void
  setDensity: (density: ListDensity) => void
  toggleInspector: () => void
  setInspectorOpen: (open: boolean) => void
  setSearchFiltersOpen: (open: boolean) => void
  setSearchExact: (exact: boolean) => void
  setGambleBanSplash: (splash: { ball: number } | null) => void
  selectNode: (nodeId: number | null, projectId?: number | null) => void
}

export const useUiStore = create<UiState>((set) => ({
  theme: (localStorage.getItem('searchive_theme') as ThemeType) || 'system',
  palette: loadInitialPalette(),
  density: loadInitialDensity(),
  inspectorOpen: localStorage.getItem('searchive_inspector') !== '0',
  searchFiltersOpen: false,
  searchExact: false,
  gambleBanSplash: null,
  selectedNodeId: null,
  selectedProjectId: null,
  setTheme: (theme) => {
    triggerThemeTransition()
    localStorage.setItem('searchive_theme', theme)
    set({ theme })
  },
  setPalette: (palette) => {
    triggerThemeTransition()
    const normalized = normalizePaletteId(palette)
    localStorage.setItem('searchive_palette', normalized)
    set({ palette: normalized })
  },
  hydrateAppearance: (theme, palette) => {
    const normalized = normalizePaletteId(palette)
    localStorage.setItem('searchive_theme', theme)
    localStorage.setItem('searchive_palette', normalized)
    set({ theme, palette: normalized })
  },
  setDensity: (density) => {
    localStorage.setItem('searchive_density', density)
    set({ density })
  },
  toggleInspector: () =>
    set((state) => {
      const next = !state.inspectorOpen
      localStorage.setItem('searchive_inspector', next ? '1' : '0')
      return { inspectorOpen: next }
    }),
  setInspectorOpen: (open) => {
    localStorage.setItem('searchive_inspector', open ? '1' : '0')
    set({ inspectorOpen: open })
  },
  setSearchFiltersOpen: (open) => set({ searchFiltersOpen: open }),
  setSearchExact: (exact) => set({ searchExact: exact }),
  setGambleBanSplash: (gambleBanSplash) => set({ gambleBanSplash }),
  selectNode: (nodeId, projectId) =>
    set((state) => ({
      selectedNodeId: nodeId,
      selectedProjectId: projectId !== undefined ? projectId : state.selectedProjectId,
    })),
}))
