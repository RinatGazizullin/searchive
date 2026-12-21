import { create } from 'zustand'
import type { ThemeType } from '@/shared/api/types'
import { COLOR_PALETTES, type PaletteId } from '@/app/theme'

function loadInitialPalette(): PaletteId {
  const saved = localStorage.getItem('searchive_palette')
  if (saved && COLOR_PALETTES.some((p) => p.id === saved)) {
    return saved as PaletteId
  }
  return 'indigo'
}

interface UiState {
  theme: ThemeType
  palette: PaletteId
  inspectorOpen: boolean
  selectedNodeId: number | null
  selectedProjectId: number | null
  setTheme: (theme: ThemeType) => void
  setPalette: (palette: PaletteId) => void
  toggleInspector: () => void
  setInspectorOpen: (open: boolean) => void
  selectNode: (nodeId: number | null, projectId?: number | null) => void
}

export const useUiStore = create<UiState>((set) => ({
  theme: (localStorage.getItem('searchive_theme') as ThemeType) || 'system',
  palette: loadInitialPalette(),
  inspectorOpen: localStorage.getItem('searchive_inspector') !== '0',
  selectedNodeId: null,
  selectedProjectId: null,
  setTheme: (theme) => {
    localStorage.setItem('searchive_theme', theme)
    set({ theme })
  },
  setPalette: (palette) => {
    localStorage.setItem('searchive_palette', palette)
    set({ palette })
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
  selectNode: (nodeId, projectId) =>
    set((state) => ({
      selectedNodeId: nodeId,
      selectedProjectId: projectId !== undefined ? projectId : state.selectedProjectId,
    })),
}))
