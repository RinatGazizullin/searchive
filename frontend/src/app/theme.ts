import { createTheme, type Shadows, type Theme } from '@mui/material/styles'

export type PaletteId = 'sapphire' | 'indigo' | 'amethyst' | 'teal' | 'emerald' | 'terracotta' | 'graphite'

export interface PaletteModeTokens {
  primary: string
  primaryHover: string
  primaryActive: string
  primaryLight: string
  onPrimary: string
  secondary: string
  secondaryHover: string
  secondaryLight: string
  primaryContainer: string
  onPrimaryContainer: string
  secondaryContainer: string
  onSecondaryContainer: string
  tertiaryContainer: string
  onTertiaryContainer: string
  surfaceDim: string
  surface: string
  surfaceContainerLow: string
  surfaceContainer: string
  surfaceContainerHigh: string
  outline: string
  outlineVariant: string
  textPrimary: string
  textSecondary: string
  textMuted: string
  okContainer: string
  onOkContainer: string
  warnContainer: string
  onWarnContainer: string
  error: string
  errorContainer: string
  onErrorContainer: string
  accentText?: string
}

export interface PalettePreset {
  id: PaletteId
  name: string
  swatch: { primary: string; sec: string; soft: string }
  light: PaletteModeTokens
  dark: PaletteModeTokens & { accentText: string }
}

export const COLOR_PALETTES: PalettePreset[] = [
  {
    id: 'sapphire',
    name: 'Сапфир',
    swatch: { primary: '#0B57D0', sec: '#C2E7FF', soft: '#D3E3FD' },
    light: {
      primary: '#0B57D0',
      primaryHover: '#0842A0',
      primaryActive: '#062E6F',
      primaryLight: '#4285F4',
      onPrimary: '#FFFFFF',
      secondary: '#00639B',
      secondaryHover: '#004A77',
      secondaryLight: '#7FCFFF',
      primaryContainer: '#D3E3FD',
      onPrimaryContainer: '#041E49',
      secondaryContainer: '#C2E7FF',
      onSecondaryContainer: '#001D35',
      tertiaryContainer: '#E8DEF8',
      onTertiaryContainer: '#1D192B',
      surfaceDim: '#F0F4F9',
      surface: '#FFFFFF',
      surfaceContainerLow: '#F8FAFD',
      surfaceContainer: '#E9EEF6',
      surfaceContainerHigh: '#DDE3EA',
      outline: '#C4C7C5',
      outlineVariant: '#E1E3E1',
      textPrimary: '#1F1F1F',
      textSecondary: '#444746',
      textMuted: '#747775',
      okContainer: '#E3F0EA',
      onOkContainer: '#15573C',
      warnContainer: '#FDF3D7',
      onWarnContainer: '#6E4600',
      error: '#B3261E',
      errorContainer: '#F9DEDC',
      onErrorContainer: '#410E0B',
    },
    dark: {
      primary: '#A8C7FA',
      primaryHover: '#D3E3FD',
      primaryActive: '#7CACF8',
      primaryLight: '#D3E3FD',
      onPrimary: '#062E6F',
      secondary: '#7FCFFF',
      secondaryHover: '#C2E7FF',
      secondaryLight: '#C2E7FF',
      accentText: '#A8C7FA',
      primaryContainer: '#0842A0',
      onPrimaryContainer: '#D3E3FD',
      secondaryContainer: '#004A77',
      onSecondaryContainer: '#C2E7FF',
      tertiaryContainer: '#4A4458',
      onTertiaryContainer: '#E8DEF8',
      surfaceDim: '#131314',
      surface: '#1B1B1D',
      surfaceContainerLow: '#1F2023',
      surfaceContainer: '#282A2C',
      surfaceContainerHigh: '#333537',
      outline: '#444746',
      outlineVariant: '#2D2F31',
      textPrimary: '#E3E3E3',
      textSecondary: '#C4C7C5',
      textMuted: '#8E918F',
      okContainer: '#1B332B',
      onOkContainer: '#B2DCC8',
      warnContainer: '#3A2C12',
      onWarnContainer: '#F5D799',
      error: '#F2B8B5',
      errorContainer: '#521D1A',
      onErrorContainer: '#F9DEDC',
    },
  },
  {
    id: 'indigo',
    name: 'Индиго',
    swatch: { primary: '#4338CA', sec: '#D8DFFA', soft: '#E0E7FF' },
    light: {
      primary: '#4338CA',
      primaryHover: '#3730A3',
      primaryActive: '#312E81',
      primaryLight: '#6366F1',
      onPrimary: '#FFFFFF',
      secondary: '#5B50D6',
      secondaryHover: '#4338CA',
      secondaryLight: '#A5B4FC',
      primaryContainer: '#E0E7FF',
      onPrimaryContainer: '#1E1B4B',
      secondaryContainer: '#D8DFFA',
      onSecondaryContainer: '#1A1F4D',
      tertiaryContainer: '#EFE2FA',
      onTertiaryContainer: '#2E1065',
      surfaceDim: '#F2F3FA',
      surface: '#FFFFFF',
      surfaceContainerLow: '#F8F8FD',
      surfaceContainer: '#EAEBF6',
      surfaceContainerHigh: '#DFE2F0',
      outline: '#C2C5D6',
      outlineVariant: '#DFE2EE',
      textPrimary: '#1A1C26',
      textSecondary: '#46485A',
      textMuted: '#73768C',
      okContainer: '#E4F0EE',
      onOkContainer: '#185549',
      warnContainer: '#FDF3D7',
      onWarnContainer: '#6E4600',
      error: '#B3261E',
      errorContainer: '#F9DEDC',
      onErrorContainer: '#410E0B',
    },
    dark: {
      primary: '#BAC3FF',
      primaryHover: '#DDE1FF',
      primaryActive: '#93A2FF',
      primaryLight: '#DDE1FF',
      onPrimary: '#1B1D66',
      secondary: '#C7CEFF',
      secondaryHover: '#E0E7FF',
      secondaryLight: '#E0E7FF',
      accentText: '#BAC3FF',
      primaryContainer: '#31358C',
      onPrimaryContainer: '#E0E7FF',
      secondaryContainer: '#2C3159',
      onSecondaryContainer: '#D8DFFA',
      tertiaryContainer: '#493866',
      onTertiaryContainer: '#EFE2FA',
      surfaceDim: '#12131A',
      surface: '#1A1B24',
      surfaceContainerLow: '#20222E',
      surfaceContainer: '#252734',
      surfaceContainerHigh: '#303344',
      outline: '#44475A',
      outlineVariant: '#2B2E3E',
      textPrimary: '#E6E7F2',
      textSecondary: '#C2C4D6',
      textMuted: '#8B8FA6',
      okContainer: '#1D3333',
      onOkContainer: '#B2DDD5',
      warnContainer: '#3A2C12',
      onWarnContainer: '#F5D799',
      error: '#F2B8B5',
      errorContainer: '#521D1A',
      onErrorContainer: '#F9DEDC',
    },
  },
  {
    id: 'amethyst',
    name: 'Аметист',
    swatch: { primary: '#6750A4', sec: '#E8DEF8', soft: '#EADDFF' },
    light: {
      primary: '#6750A4',
      primaryHover: '#4F378B',
      primaryActive: '#381E72',
      primaryLight: '#9A82DB',
      onPrimary: '#FFFFFF',
      secondary: '#7D5260',
      secondaryHover: '#633B48',
      secondaryLight: '#EFB8C8',
      primaryContainer: '#EADDFF',
      onPrimaryContainer: '#21005D',
      secondaryContainer: '#E8DEF8',
      onSecondaryContainer: '#1D192B',
      tertiaryContainer: '#FFD8E4',
      onTertiaryContainer: '#31111D',
      surfaceDim: '#F5F2FA',
      surface: '#FFFFFF',
      surfaceContainerLow: '#FAF8FD',
      surfaceContainer: '#EFEAF6',
      surfaceContainerHigh: '#E5DFEE',
      outline: '#C8C2D4',
      outlineVariant: '#E4DFEE',
      textPrimary: '#1D1B20',
      textSecondary: '#49454F',
      textMuted: '#79747E',
      okContainer: '#E6F0EC',
      onOkContainer: '#225442',
      warnContainer: '#FDF3D7',
      onWarnContainer: '#6E4600',
      error: '#B3261E',
      errorContainer: '#F9DEDC',
      onErrorContainer: '#410E0B',
    },
    dark: {
      primary: '#D0BCFF',
      primaryHover: '#EADDFF',
      primaryActive: '#B69DF8',
      primaryLight: '#EADDFF',
      onPrimary: '#381E72',
      secondary: '#CCC2DC',
      secondaryHover: '#E8DEF8',
      secondaryLight: '#E8DEF8',
      accentText: '#D0BCFF',
      primaryContainer: '#4F378B',
      onPrimaryContainer: '#EADDFF',
      secondaryContainer: '#4A4458',
      onSecondaryContainer: '#E8DEF8',
      tertiaryContainer: '#633B48',
      onTertiaryContainer: '#FFD8E4',
      surfaceDim: '#141218',
      surface: '#1D1B20',
      surfaceContainerLow: '#232028',
      surfaceContainer: '#2B2930',
      surfaceContainerHigh: '#36343B',
      outline: '#4A4652',
      outlineVariant: '#302D37',
      textPrimary: '#E6E0E9',
      textSecondary: '#CAC4D0',
      textMuted: '#938F99',
      okContainer: '#23332E',
      onOkContainer: '#B9DCCE',
      warnContainer: '#3A2C12',
      onWarnContainer: '#F5D799',
      error: '#F2B8B5',
      errorContainer: '#521D1A',
      onErrorContainer: '#F9DEDC',
    },
  },
  {
    id: 'teal',
    name: 'Бирюза',
    swatch: { primary: '#006874', sec: '#CDE7EC', soft: '#97F0FF' },
    light: {
      primary: '#006874',
      primaryHover: '#004F58',
      primaryActive: '#00363D',
      primaryLight: '#26A6B5',
      onPrimary: '#FFFFFF',
      secondary: '#4A6267',
      secondaryHover: '#334B4F',
      secondaryLight: '#B1CBD0',
      primaryContainer: '#97F0FF',
      onPrimaryContainer: '#001F24',
      secondaryContainer: '#CDE7EC',
      onSecondaryContainer: '#051F23',
      tertiaryContainer: '#DAE2FF',
      onTertiaryContainer: '#0E1B37',
      surfaceDim: '#EFF5F6',
      surface: '#FFFFFF',
      surfaceContainerLow: '#F6FAFB',
      surfaceContainer: '#E5EFF1',
      surfaceContainerHigh: '#D8E6E9',
      outline: '#BFC8CA',
      outlineVariant: '#DCE5E7',
      textPrimary: '#171D1E',
      textSecondary: '#3F484A',
      textMuted: '#6F797A',
      okContainer: '#E0F2EE',
      onOkContainer: '#0F594C',
      warnContainer: '#FDF3D7',
      onWarnContainer: '#6E4600',
      error: '#B3261E',
      errorContainer: '#F9DEDC',
      onErrorContainer: '#410E0B',
    },
    dark: {
      primary: '#4FD8EB',
      primaryHover: '#97F0FF',
      primaryActive: '#26BFCF',
      primaryLight: '#97F0FF',
      onPrimary: '#00363D',
      secondary: '#B1CBD0',
      secondaryHover: '#CDE7EC',
      secondaryLight: '#CDE7EC',
      accentText: '#4FD8EB',
      primaryContainer: '#004F58',
      onPrimaryContainer: '#97F0FF',
      secondaryContainer: '#334B4F',
      onSecondaryContainer: '#CDE7EC',
      tertiaryContainer: '#3B4664',
      onTertiaryContainer: '#DAE2FF',
      surfaceDim: '#0F1415',
      surface: '#171D1E',
      surfaceContainerLow: '#1D2426',
      surfaceContainer: '#232B2C',
      surfaceContainerHigh: '#2E3738',
      outline: '#3F4B4D',
      outlineVariant: '#273032',
      textPrimary: '#DEE3E5',
      textSecondary: '#BFC8CA',
      textMuted: '#899294',
      okContainer: '#173430',
      onOkContainer: '#A7DDD4',
      warnContainer: '#3A2C12',
      onWarnContainer: '#F5D799',
      error: '#F2B8B5',
      errorContainer: '#521D1A',
      onErrorContainer: '#F9DEDC',
    },
  },
  {
    id: 'emerald',
    name: 'Изумруд',
    swatch: { primary: '#146C2E', sec: '#D3E8D8', soft: '#C4EED0' },
    light: {
      primary: '#146C2E',
      primaryHover: '#0F5223',
      primaryActive: '#0A3818',
      primaryLight: '#34A853',
      onPrimary: '#FFFFFF',
      secondary: '#4F6353',
      secondaryHover: '#384B3C',
      secondaryLight: '#B7CCB9',
      primaryContainer: '#C4EED0',
      onPrimaryContainer: '#072711',
      secondaryContainer: '#D3E8D8',
      onSecondaryContainer: '#0D2013',
      tertiaryContainer: '#CFE5FF',
      onTertiaryContainer: '#001D36',
      surfaceDim: '#F0F6F2',
      surface: '#FFFFFF',
      surfaceContainerLow: '#F7FBF8',
      surfaceContainer: '#E6F0EA',
      surfaceContainerHigh: '#D9E7DF',
      outline: '#BCC9C0',
      outlineVariant: '#DBE6DE',
      textPrimary: '#181E1A',
      textSecondary: '#414943',
      textMuted: '#717972',
      okContainer: '#E0F1E5',
      onOkContainer: '#135A29',
      warnContainer: '#FDF3D7',
      onWarnContainer: '#6E4600',
      error: '#B3261E',
      errorContainer: '#F9DEDC',
      onErrorContainer: '#410E0B',
    },
    dark: {
      primary: '#6DD58C',
      primaryHover: '#C4EED0',
      primaryActive: '#4EBD70',
      primaryLight: '#C4EED0',
      onPrimary: '#0A3818',
      secondary: '#B7CCB9',
      secondaryHover: '#D3E8D8',
      secondaryLight: '#D3E8D8',
      accentText: '#6DD58C',
      primaryContainer: '#0F5223',
      onPrimaryContainer: '#C4EED0',
      secondaryContainer: '#2E4B38',
      onSecondaryContainer: '#D3E8D8',
      tertiaryContainer: '#264866',
      onTertiaryContainer: '#CFE5FF',
      surfaceDim: '#101512',
      surface: '#181E1A',
      surfaceContainerLow: '#1E2520',
      surfaceContainer: '#242C27',
      surfaceContainerHigh: '#2E3832',
      outline: '#404D45',
      outlineVariant: '#28322C',
      textPrimary: '#E0E6E1',
      textSecondary: '#BCC9C0',
      textMuted: '#8A948D',
      okContainer: '#1D3726',
      onOkContainer: '#B5E0C2',
      warnContainer: '#3A2C12',
      onWarnContainer: '#F5D799',
      error: '#F2B8B5',
      errorContainer: '#521D1A',
      onErrorContainer: '#F9DEDC',
    },
  },
  {
    id: 'terracotta',
    name: 'Терракота',
    swatch: { primary: '#A8381E', sec: '#F5DDD6', soft: '#FFDAD2' },
    light: {
      primary: '#A8381E',
      primaryHover: '#872A14',
      primaryActive: '#661C0A',
      primaryLight: '#D9664A',
      onPrimary: '#FFFFFF',
      secondary: '#77574E',
      secondaryHover: '#5D4038',
      secondaryLight: '#E7BDB2',
      primaryContainer: '#FFDAD2',
      onPrimaryContainer: '#3D0700',
      secondaryContainer: '#F5DDD6',
      onSecondaryContainer: '#2C1510',
      tertiaryContainer: '#F5E1B8',
      onTertiaryContainer: '#261900',
      surfaceDim: '#FAF3F0',
      surface: '#FFFFFF',
      surfaceContainerLow: '#FCF8F6',
      surfaceContainer: '#F3E9E4',
      surfaceContainerHigh: '#E9DBD4',
      outline: '#D8C2BB',
      outlineVariant: '#EFE0DA',
      textPrimary: '#231917',
      textSecondary: '#53433F',
      textMuted: '#85736E',
      okContainer: '#ECEFE1',
      onOkContainer: '#425021',
      warnContainer: '#FDF3D7',
      onWarnContainer: '#6E4600',
      error: '#B3261E',
      errorContainer: '#F9DEDC',
      onErrorContainer: '#410E0B',
    },
    dark: {
      primary: '#FFB4A2',
      primaryHover: '#FFDAD2',
      primaryActive: '#F2947E',
      primaryLight: '#FFDAD2',
      onPrimary: '#5E1605',
      secondary: '#E7BDB2',
      secondaryHover: '#F5DDD6',
      secondaryLight: '#F5DDD6',
      accentText: '#FFB4A2',
      primaryContainer: '#86260F',
      onPrimaryContainer: '#FFDAD2',
      secondaryContainer: '#5B3F38',
      onSecondaryContainer: '#F5DDD6',
      tertiaryContainer: '#534525',
      onTertiaryContainer: '#F5E1B8',
      surfaceDim: '#181210',
      surface: '#211A18',
      surfaceContainerLow: '#28201D',
      surfaceContainer: '#2F2623',
      surfaceContainerHigh: '#3B302C',
      outline: '#52433E',
      outlineVariant: '#362C29',
      textPrimary: '#F0DFDB',
      textSecondary: '#D4C0BA',
      textMuted: '#9E8B85',
      okContainer: '#333524',
      onOkContainer: '#D3D9B4',
      warnContainer: '#3A2C12',
      onWarnContainer: '#F5D799',
      error: '#F2B8B5',
      errorContainer: '#521D1A',
      onErrorContainer: '#F9DEDC',
    },
  },
  {
    id: 'graphite',
    name: 'Графит',
    swatch: { primary: '#2B2F36', sec: '#E2E5EA', soft: '#DDE1E6' },
    light: {
      primary: '#2B2F36',
      primaryHover: '#15181C',
      primaryActive: '#0B0D10',
      primaryLight: '#5C626E',
      onPrimary: '#FFFFFF',
      secondary: '#525760',
      secondaryHover: '#3A3E46',
      secondaryLight: '#BFC4CC',
      primaryContainer: '#DDE1E6',
      onPrimaryContainer: '#111317',
      secondaryContainer: '#E2E5EA',
      onSecondaryContainer: '#1A1D21',
      tertiaryContainer: '#E7E8EC',
      onTertiaryContainer: '#23262B',
      surfaceDim: '#F3F4F6',
      surface: '#FFFFFF',
      surfaceContainerLow: '#F8F9FA',
      surfaceContainer: '#EAECEF',
      surfaceContainerHigh: '#DFE2E7',
      outline: '#C5C8CE',
      outlineVariant: '#E1E3E8',
      textPrimary: '#1A1C20',
      textSecondary: '#484C54',
      textMuted: '#767B85',
      okContainer: '#E6ECE8',
      onOkContainer: '#2C4639',
      warnContainer: '#FDF3D7',
      onWarnContainer: '#6E4600',
      error: '#B3261E',
      errorContainer: '#F9DEDC',
      onErrorContainer: '#410E0B',
    },
    dark: {
      primary: '#D8DCE3',
      primaryHover: '#F3F4F6',
      primaryActive: '#BFC4CC',
      primaryLight: '#ECEFF4',
      onPrimary: '#181A1E',
      secondary: '#C3C8D1',
      secondaryHover: '#E2E5EA',
      secondaryLight: '#E2E5EA',
      accentText: '#D8DCE3',
      primaryContainer: '#3A3E46',
      onPrimaryContainer: '#ECEFF4',
      secondaryContainer: '#33373E',
      onSecondaryContainer: '#E2E5EA',
      tertiaryContainer: '#3B3E45',
      onTertiaryContainer: '#E7E8EC',
      surfaceDim: '#121315',
      surface: '#1A1B1E',
      surfaceContainerLow: '#202226',
      surfaceContainer: '#26282C',
      surfaceContainerHigh: '#32353B',
      outline: '#444850',
      outlineVariant: '#2B2E34',
      textPrimary: '#E6E8EC',
      textSecondary: '#C2C5CC',
      textMuted: '#8D919A',
      okContainer: '#252E2A',
      onOkContainer: '#BFD1C7',
      warnContainer: '#3A2C12',
      onWarnContainer: '#F5D799',
      error: '#F2B8B5',
      errorContainer: '#521D1A',
      onErrorContainer: '#F9DEDC',
    },
  },
]

const LEGACY_PALETTE_MAP: Record<string, PaletteId> = {
  blue: 'sapphire',
  indigo: 'indigo',
  purple: 'amethyst',
  pink: 'amethyst',
  green: 'emerald',
  red: 'terracotta',
  orange: 'terracotta',
  yellow: 'terracotta',
}

export function normalizePaletteId(raw?: string | null): PaletteId {
  if (!raw) return 'sapphire'
  if (COLOR_PALETTES.some((p) => p.id === raw)) return raw as PaletteId
  return LEGACY_PALETTE_MAP[raw] ?? 'sapphire'
}

export function getPalettePreset(id?: PaletteId | null): PalettePreset {
  const normalized = normalizePaletteId(id)
  return COLOR_PALETTES.find((p) => p.id === normalized) ?? COLOR_PALETTES[0]
}

export interface SurfaceTokens {
  surfaceDim: string
  surface: string
  surfaceContainerLow: string
  surfaceContainer: string
  surfaceContainerHigh: string
  primaryContainer: string
  onPrimaryContainer: string
  secondaryContainer: string
  onSecondaryContainer: string
  tertiaryContainer: string
  onTertiaryContainer: string
  okContainer: string
  onOkContainer: string
  warnContainer: string
  onWarnContainer: string
  error: string
  errorContainer: string
  onErrorContainer: string
  outline: string
  outlineVariant: string
  textMuted: string
  authPanelBg: string
  authPanelAccent: string
}

let activePaletteId: PaletteId = 'sapphire'

export function getSurfaceTokens(mode: 'light' | 'dark', paletteId: PaletteId = activePaletteId): SurfaceTokens {
  const preset = getPalettePreset(paletteId)
  const p = mode === 'dark' ? preset.dark : preset.light
  return {
    surfaceDim: p.surfaceDim,
    surface: p.surface,
    surfaceContainerLow: p.surfaceContainerLow,
    surfaceContainer: p.surfaceContainer,
    surfaceContainerHigh: p.surfaceContainerHigh,
    primaryContainer: p.primaryContainer,
    onPrimaryContainer: p.onPrimaryContainer,
    secondaryContainer: p.secondaryContainer,
    onSecondaryContainer: p.onSecondaryContainer,
    tertiaryContainer: p.tertiaryContainer,
    onTertiaryContainer: p.onTertiaryContainer,
    okContainer: p.okContainer,
    onOkContainer: p.onOkContainer,
    warnContainer: p.warnContainer,
    onWarnContainer: p.onWarnContainer,
    error: p.error,
    errorContainer: p.errorContainer,
    onErrorContainer: p.onErrorContainer,
    outline: p.outline,
    outlineVariant: p.outlineVariant,
    textMuted: p.textMuted,
    authPanelBg: mode === 'dark' ? p.surfaceContainerLow : p.primaryContainer,
    authPanelAccent: mode === 'dark' ? preset.dark.accentText : p.primary,
  }
}

const NO_SHADOWS = Array(25).fill('none') as Shadows

export function buildTheme(mode: 'light' | 'dark', paletteId: PaletteId = 'sapphire'): Theme {
  activePaletteId = normalizePaletteId(paletteId)
  const preset = getPalettePreset(activePaletteId)
  const s = getSurfaceTokens(mode, activePaletteId)
  const isLight = mode === 'light'
  const p = isLight ? preset.light : preset.dark
  const darkAccentText = preset.dark.accentText

  return createTheme({
    shadows: NO_SHADOWS,
    palette: {
      mode,
      primary: {
        main: p.primary,
        light: p.primaryLight,
        dark: p.primaryHover,
        contrastText: p.onPrimary,
      },
      secondary: {
        main: p.secondary,
        light: p.secondaryLight,
        dark: p.secondaryHover,
        contrastText: p.onPrimary,
      },
      info: {
        main: p.primary,
        contrastText: p.onPrimary,
      },
      success: {
        main: s.onOkContainer,
      },
      warning: {
        main: s.onWarnContainer,
      },
      error: {
        main: s.error,
      },
      background: {
        default: s.surfaceDim,
        paper: s.surface,
      },
      text: {
        primary: p.textPrimary,
        secondary: p.textSecondary,
      },
      divider: s.outlineVariant,
    },
    shape: { borderRadius: 14 },
    typography: {
      fontFamily: '"Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
      h3: { fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif', fontWeight: 700, letterSpacing: '-0.025em' },
      h4: { fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif', fontWeight: 700, letterSpacing: '-0.02em' },
      h5: { fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif', fontWeight: 600, letterSpacing: '-0.015em' },
      h6: { fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif', fontWeight: 600, letterSpacing: '-0.01em' },
      subtitle1: { fontWeight: 600 },
      subtitle2: { fontWeight: 600 },
      button: { textTransform: 'none', fontWeight: 500, letterSpacing: 0 },
    },
    components: {
      MuiCssBaseline: {
        styleOverrides: {
          ':root': {
            '--m3-ease-std': 'cubic-bezier(0.2, 0, 0, 1)',
            '--m3-ease-spring': 'cubic-bezier(0.34, 1.4, 0.64, 1)',
            '--m3-dur': '200ms',
            '--md-primary': p.primary,
            '--md-primary-hover': p.primaryHover,
            '--md-on-primary': p.onPrimary,
            '--md-secondary': p.secondary,
            '--md-primary-container': s.primaryContainer,
            '--md-on-primary-container': s.onPrimaryContainer,
            '--md-secondary-container': s.secondaryContainer,
            '--md-on-secondary-container': s.onSecondaryContainer,
            '--md-tertiary-container': s.tertiaryContainer,
            '--md-on-tertiary-container': s.onTertiaryContainer,
            '--md-surface-dim': s.surfaceDim,
            '--md-surface': s.surface,
            '--md-surface-container-low': s.surfaceContainerLow,
            '--md-surface-container': s.surfaceContainer,
            '--md-surface-container-high': s.surfaceContainerHigh,
            '--md-outline': s.outline,
            '--md-outline-variant': s.outlineVariant,
            '--md-on-surface': p.textPrimary,
            '--md-on-surface-variant': p.textSecondary,
            '--md-on-surface-muted': s.textMuted,
            '--md-ok-container': s.okContainer,
            '--md-on-ok-container': s.onOkContainer,
            '--md-warn-container': s.warnContainer,
            '--md-on-warn-container': s.onWarnContainer,
            '--md-error': s.error,
            '--md-error-container': s.errorContainer,
            '--md-on-error-container': s.onErrorContainer,
          },
          html: { height: '100%', colorScheme: mode },
          body: {
            height: '100%',
            backgroundColor: s.surfaceDim,
            color: p.textPrimary,
            scrollbarWidth: 'thin',
            WebkitFontSmoothing: 'antialiased',
          },
          '#root': { height: '100%' },
          'input[type="number"]::-webkit-outer-spin-button, input[type="number"]::-webkit-inner-spin-button': {
            WebkitAppearance: 'none',
            margin: 0,
          },
          'input[type="number"]': {
            MozAppearance: 'textfield',
          },
          'input:-webkit-autofill, input:-webkit-autofill:hover, input:-webkit-autofill:focus, textarea:-webkit-autofill': {
            WebkitBoxShadow: `0 0 0 100px ${s.surface} inset !important`,
            WebkitTextFillColor: `${p.textPrimary} !important`,
            caretColor: p.textPrimary,
            transition: 'background-color 9999s ease-out 0s',
          },
          mark: {
            backgroundColor: s.secondaryContainer,
            color: s.onSecondaryContainer,
            borderRadius: 3,
            padding: '0 2px',
            fontWeight: 500,
          },
          '@keyframes m3SlowSpin': {
            from: { transform: 'rotate(0deg)' },
            to: { transform: 'rotate(360deg)' },
          },
          '@keyframes m3SlowSpinRev': {
            from: { transform: 'rotate(360deg)' },
            to: { transform: 'rotate(0deg)' },
          },
          '@keyframes m3FloatSpin': {
            '0%, 100%': { transform: 'translateY(0px) rotate(0deg)' },
            '50%': { transform: 'translateY(-4px) rotate(45deg)' },
          },
          '@keyframes m3AuthCurtain': {
            '0%': { transform: 'translateX(0%)', borderRadius: '0px' },
            '14%': { transform: 'translateX(0%)', borderRadius: '0px' },
            '100%': { transform: 'translateX(-52%)', borderRadius: '0 44px 44px 0' },
          },
          '@keyframes m3AuthCardIn': {
            '0%': { opacity: 0, transform: 'translateX(44px) scale(0.95)' },
            '100%': { opacity: 1, transform: 'translateX(0) scale(1)' },
          },
          '@keyframes m3AuthHeroIn': {
            '0%': { opacity: 0, transform: 'translateY(16px)' },
            '100%': { opacity: 1, transform: 'translateY(0)' },
          },
          '@keyframes m3WaveSlide': {
            from: { transform: 'translateX(0)' },
            to: { transform: 'translateX(-24px)' },
          },
          '@keyframes m3PaneIn': {
            from: { opacity: 0.76, transform: 'translateY(5px)' },
            to: { opacity: 1, transform: 'translateY(0)' },
          },
          '@keyframes m3ErrShake': {
            '0%, 100%': { transform: 'translateX(0)' },
            '25%': { transform: 'translateX(-4px)' },
            '75%': { transform: 'translateX(4px)' },
          },
          '@keyframes m3CheckPop': {
            '0%': { transform: 'scale(0.84)' },
            '60%': { transform: 'scale(1.1)' },
            '100%': { transform: 'scale(1)' },
          },
          '@keyframes m3PulseDot': {
            '0%, 100%': { opacity: 1, transform: 'scale(1)' },
            '50%': { opacity: 0.3, transform: 'scale(0.82)' },
          },
          '@keyframes m3BadgeShimmer': {
            '0%': { transform: 'translateX(-140%) skewX(-18deg)' },
            '100%': { transform: 'translateX(260%) skewX(-18deg)' },
          },
          '@keyframes m3BadgePop': {
            '0%': { opacity: 0.5, transform: 'scale(0.88)' },
            '65%': { opacity: 1, transform: 'scale(1.04)' },
            '100%': { opacity: 1, transform: 'scale(1)' },
          },
          '@keyframes m3BanSlam': {
            '0%': { opacity: 0, transform: 'scale(2.4) rotate(-6deg)' },
            '55%': { opacity: 1, transform: 'scale(0.92) rotate(2deg)' },
            '78%': { transform: 'scale(1.06) rotate(-1deg)' },
            '100%': { opacity: 1, transform: 'scale(1) rotate(0deg)' },
          },
          '@keyframes m3BanShake': {
            '0%, 100%': { transform: 'translate3d(0, 0, 0)' },
            '15%': { transform: 'translate3d(-12px, -6px, 0)' },
            '30%': { transform: 'translate3d(10px, 8px, 0)' },
            '45%': { transform: 'translate3d(-8px, 5px, 0)' },
            '60%': { transform: 'translate3d(7px, -4px, 0)' },
            '75%': { transform: 'translate3d(-4px, 2px, 0)' },
          },
          '@keyframes m3BanPulse': {
            '0%, 100%': { opacity: 0.78, transform: 'scale(1)' },
            '50%': { opacity: 1, transform: 'scale(1.08)' },
          },
          '@keyframes m3ToastUp': {
            from: { opacity: 0, transform: 'translateY(10px) scale(0.97)' },
            to: { opacity: 1, transform: 'translateY(0) scale(1)' },
          },
          '@keyframes m3DockIn': {
            from: { opacity: 0, transform: 'translateY(22px) scale(0.95)' },
            to: { opacity: 1, transform: 'translateY(0) scale(1)' },
          },
          '@keyframes m3DockOut': {
            from: { opacity: 1, transform: 'translateY(0) scale(1)' },
            to: { opacity: 0, transform: 'translateY(18px) scale(0.95)' },
          },
          '.m3-glide-no-bg-transition': {
            transitionProperty: 'border-radius, color, transform !important',
          },
          'html.theme-transitioning, html.theme-transitioning *, html.theme-transitioning *::before, html.theme-transitioning *::after': {
            transitionProperty:
              'background-color, color, border-color, outline-color, fill, stroke, box-shadow, text-decoration-color !important',
            transitionDuration: '360ms !important',
            transitionTimingFunction: 'cubic-bezier(0.2, 0, 0, 1) !important',
            transitionDelay: '0ms !important',
          },
        },
      },
      MuiButtonBase: {
        styleOverrides: {
          root: {
            overflow: 'hidden',
            '& .MuiTouchRipple-root': {
              borderRadius: 'inherit',
            },
            '&:focus-visible': {
              outline: `2px solid ${p.primary}`,
              outlineOffset: 2,
            },
          },
        },
      },
      MuiButton: {
        defaultProps: {
          disableElevation: true,
        },
        styleOverrides: {
          root: {
            borderRadius: 21,
            boxShadow: 'none',
            paddingLeft: 16,
            paddingRight: 16,
            userSelect: 'none',
            transition:
              'background-color 180ms cubic-bezier(0.2, 0, 0, 1), border-color 180ms cubic-bezier(0.2, 0, 0, 1), color 180ms cubic-bezier(0.2, 0, 0, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1), transform 180ms cubic-bezier(0.34, 1.4, 0.64, 1)',
            '&:hover': { boxShadow: 'none' },
            '&:active': { boxShadow: 'none', borderRadius: 10, transform: 'scale(0.97)' },
          },
          sizeSmall: {
            height: 32,
            borderRadius: 16,
            paddingLeft: 13,
            paddingRight: 13,
            fontSize: '0.8125rem',
          },
          sizeMedium: {
            height: 36,
            borderRadius: 18,
            fontSize: '0.84375rem',
          },
          sizeLarge: {
            height: 44,
            borderRadius: 22,
            paddingLeft: 22,
            paddingRight: 22,
            fontSize: '0.9375rem',
          },
          containedPrimary: {
            backgroundColor: p.primary,
            color: p.onPrimary,
            '&:hover': { backgroundColor: p.primaryHover },
            '&:active': { backgroundColor: p.primaryActive },
          },
          containedSecondary: {
            backgroundColor: s.secondaryContainer,
            color: s.onSecondaryContainer,
            '&:hover': { backgroundColor: s.primaryContainer, color: s.onPrimaryContainer },
          },
          containedError: {
            backgroundColor: s.errorContainer,
            color: s.onErrorContainer,
            '&:hover': { filter: 'brightness(0.95)', backgroundColor: s.errorContainer },
          },
          outlinedPrimary: {
            borderColor: s.outline,
            color: isLight ? p.primary : darkAccentText,
            backgroundColor: 'transparent',
            '&:hover': {
              borderColor: isLight ? p.primary : p.primaryLight,
              backgroundColor: s.surfaceContainer,
            },
          },
          outlinedInherit: {
            borderColor: s.outline,
            '&:hover': { backgroundColor: s.surfaceContainer },
          },
          textPrimary: {
            color: isLight ? p.primary : darkAccentText,
            '&:hover': { backgroundColor: s.surfaceContainer },
          },
          textInherit: {
            '&:hover': { backgroundColor: s.surfaceContainer },
          },
        },
      },
      MuiIconButton: {
        styleOverrides: {
          root: {
            borderRadius: 20,
            transition:
              'background-color 180ms cubic-bezier(0.2, 0, 0, 1), color 180ms cubic-bezier(0.2, 0, 0, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1), transform 180ms cubic-bezier(0.34, 1.4, 0.64, 1)',
            '&:hover': { backgroundColor: s.surfaceContainerHigh },
            '&:active': { borderRadius: 11, transform: 'scale(0.94)' },
          },
        },
      },
      MuiToggleButtonGroup: {
        styleOverrides: {
          root: {
            borderRadius: 18,
            border: `1px solid ${s.outline}`,
            overflow: 'hidden',
          },
          grouped: {
            border: 'none',
            borderRadius: 0,
            padding: '5px 12px',
            color: p.textSecondary,
            transition: 'background-color 180ms cubic-bezier(0.2, 0, 0, 1), color 180ms cubic-bezier(0.2, 0, 0, 1)',
            '&.Mui-selected': {
              backgroundColor: s.secondaryContainer,
              color: s.onSecondaryContainer,
              '&:hover': { backgroundColor: s.secondaryContainer },
            },
            '&:hover': { backgroundColor: s.surfaceContainer },
          },
        },
      },
      MuiOutlinedInput: {
        styleOverrides: {
          root: {
            borderRadius: 12,
            backgroundColor: s.surface,
            transition: 'border-color 180ms cubic-bezier(0.2, 0, 0, 1)',
            '& .MuiOutlinedInput-notchedOutline': { borderColor: s.outline },
            '&:hover .MuiOutlinedInput-notchedOutline': { borderColor: p.textSecondary },
            '&.Mui-focused .MuiOutlinedInput-notchedOutline': { borderColor: p.primary, borderWidth: 1.5 },
            '&.Mui-error .MuiOutlinedInput-notchedOutline': { borderColor: s.error, borderWidth: 1.5 },
            '&.Mui-error': { animation: 'm3ErrShake 240ms cubic-bezier(0.2, 0, 0, 1)' },
            '&:not(.MuiInputBase-multiline):not(.MuiInputBase-sizeSmall)': { height: 44 },
            '&.MuiInputBase-sizeSmall:not(.MuiInputBase-multiline)': { height: 38 },
          },
          multiline: { padding: '10px 14px' },
          input: { padding: '10px 14px' },
          inputMultiline: { padding: 0 },
          inputSizeSmall: { padding: '8px 12px' },
        },
      },
      MuiFormHelperText: {
        styleOverrides: {
          root: {
            marginLeft: 2,
            marginTop: 4,
            fontSize: '0.75rem',
            lineHeight: 1.35,
            '&.Mui-error': { color: s.error },
          },
        },
      },
      MuiInputLabel: {
        styleOverrides: {
          outlined: {
            '&:not(.MuiInputLabel-shrink):not(.MuiInputLabel-sizeSmall)': {
              transform: 'translate(14px, 11px) scale(1)',
            },
          },
        },
      },
      MuiCheckbox: {
        styleOverrides: {
          root: {
            color: p.textSecondary,
            '&.Mui-checked': {
              color: p.primary,
              '& svg': { animation: 'm3CheckPop 260ms cubic-bezier(0.34, 1.4, 0.64, 1)' },
            },
          },
        },
      },
      MuiCard: {
        defaultProps: { elevation: 0 },
        styleOverrides: {
          root: {
            borderRadius: 16,
            boxShadow: 'none',
            border: `1px solid ${s.outlineVariant}`,
            backgroundImage: 'none',
          },
        },
      },
      MuiPaper: {
        defaultProps: { elevation: 0 },
        styleOverrides: {
          root: {
            boxShadow: 'none',
            backgroundImage: 'none',
          },
          outlined: {
            borderColor: s.outlineVariant,
          },
        },
      },
      MuiDialog: {
        styleOverrides: {
          paper: {
            borderRadius: 24,
            border: `1px solid ${s.outlineVariant}`,
            boxShadow: 'none',
          },
        },
      },
      MuiMenu: {
        styleOverrides: {
          paper: {
            borderRadius: 12,
            border: `1px solid ${s.outlineVariant}`,
            boxShadow: 'none',
            marginTop: 4,
            padding: 4,
          },
          list: {
            padding: 0,
            display: 'flex',
            flexDirection: 'column',
            gap: 2,
            '& .MuiDivider-root': {
              marginTop: 4,
              marginBottom: 4,
            },
          },
        },
      },
      MuiMenuItem: {
        styleOverrides: {
          root: {
            borderRadius: 8,
            minHeight: 36,
            fontSize: '0.84375rem',
            transition: 'background-color 160ms cubic-bezier(0.2, 0, 0, 1), transform 160ms cubic-bezier(0.34, 1.4, 0.64, 1)',
            '& + .MuiDivider-root': {
              marginTop: 4,
              marginBottom: 4,
            },
            '&:hover': { backgroundColor: s.surfaceContainer },
            '&:active': { transform: 'scale(0.98)' },
            '&.Mui-selected': {
              backgroundColor: s.secondaryContainer,
              color: s.onSecondaryContainer,
              fontWeight: 500,
              '&:hover': { backgroundColor: s.secondaryContainer },
            },
          },
        },
      },
      MuiChip: {
        styleOverrides: {
          root: {
            borderRadius: 10,
            fontWeight: 500,
            overflow: 'hidden',
            userSelect: 'none',
            transition:
              'border-radius 220ms cubic-bezier(0.2, 0, 0, 1), background-color 180ms cubic-bezier(0.2, 0, 0, 1), border-color 180ms cubic-bezier(0.2, 0, 0, 1), transform 180ms cubic-bezier(0.34, 1.4, 0.64, 1)',
            '&:active': { transform: 'scale(0.97)' },
          },
          sizeSmall: {
            height: 28,
            paddingLeft: 6,
            paddingRight: 6,
          },
          iconSmall: {
            fontSize: 15,
            marginLeft: 4,
            marginRight: -2,
          },
          labelSmall: {
            paddingLeft: 8,
            paddingRight: 8,
          },
          outlined: {
            borderColor: s.outline,
          },
        },
      },
      MuiTableCell: {
        styleOverrides: {
          head: {
            fontSize: '0.78rem',
            fontWeight: 500,
            color: p.textSecondary,
            borderBottomColor: s.outlineVariant,
            backgroundColor: s.surface,
            whiteSpace: 'nowrap',
          },
          body: {
            borderBottomColor: s.outlineVariant,
          },
        },
      },
      MuiTableRow: {
        styleOverrides: {
          root: {
            userSelect: 'none',
            '&.MuiTableRow-hover:hover': { backgroundColor: s.surfaceDim },
            '&.Mui-selected': {
              backgroundColor: s.secondaryContainer,
              '&:hover': { backgroundColor: s.secondaryContainer },
            },
          },
        },
      },
      MuiTab: {
        styleOverrides: {
          root: {
            textTransform: 'none',
            fontWeight: 500,
            minHeight: 42,
            borderRadius: '8px 8px 0 0',
            whiteSpace: 'nowrap',
            transition: 'color 180ms cubic-bezier(0.2, 0, 0, 1), background-color 180ms cubic-bezier(0.2, 0, 0, 1)',
            '&:hover': { backgroundColor: s.surfaceDim },
          },
        },
      },
      MuiTabs: {
        styleOverrides: {
          indicator: {
            height: 3,
            borderRadius: '3px 3px 0 0',
            transition: 'all 260ms cubic-bezier(0.22, 1.12, 0.36, 1)',
          },
        },
      },
      MuiTooltip: {
        styleOverrides: {
          tooltip: {
            borderRadius: 8,
            fontSize: '0.75rem',
            backgroundColor: isLight ? p.textPrimary : s.surfaceContainerHigh,
            color: isLight ? '#FFFFFF' : p.textPrimary,
            border: isLight ? 'none' : `1px solid ${s.outlineVariant}`,
          },
        },
      },
      MuiListItemButton: {
        styleOverrides: {
          root: {
            borderRadius: 20,
            transition:
              'background-color 180ms cubic-bezier(0.2, 0, 0, 1), border-radius 180ms cubic-bezier(0.2, 0, 0, 1), transform 180ms cubic-bezier(0.34, 1.4, 0.64, 1)',
            '&:hover': { backgroundColor: s.surfaceContainerHigh },
            '&:active': { borderRadius: 12, transform: 'scale(0.98)' },
            '&.Mui-selected': {
              backgroundColor: s.secondaryContainer,
              color: s.onSecondaryContainer,
              fontWeight: 600,
              '& .MuiListItemIcon-root': { color: s.onSecondaryContainer },
              '&:hover': { backgroundColor: s.secondaryContainer },
            },
          },
        },
      },
      MuiSnackbarContent: {
        styleOverrides: {
          root: {
            borderRadius: 14,
            boxShadow: 'none',
            backgroundColor: s.surfaceContainerHigh,
            color: p.textPrimary,
            border: `1px solid ${s.outlineVariant}`,
          },
        },
      },
    },
  })
}
