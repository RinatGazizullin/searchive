import { createTheme, type Shadows, type Theme } from '@mui/material/styles'
import { amber, blue, deepPurple, green, indigo, orange, pink, red, yellow } from '@mui/material/colors'

export type PaletteId = 'red' | 'orange' | 'yellow' | 'green' | 'blue' | 'indigo' | 'purple' | 'pink'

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
  surfaceContainer: string
  surfaceContainerHigh: string
  outline: string
  outlineVariant: string
  textPrimary: string
  textSecondary: string
  accentText?: string
}

export interface PalettePreset {
  id: PaletteId
  name: string
  light: PaletteModeTokens
  dark: PaletteModeTokens & { accentText: string }
}

// Strict Google Material Design palettes from @mui/material/colors
export const COLOR_PALETTES: PalettePreset[] = [
  {
    id: 'red',
    name: 'Красный',
    light: {
      primary: red[600],
      primaryHover: red[700],
      primaryActive: red[800],
      primaryLight: red[400],
      onPrimary: '#FFFFFF',
      secondary: pink[600],
      secondaryHover: pink[700],
      secondaryLight: pink[400],
      primaryContainer: red[100],
      onPrimaryContainer: red[900],
      secondaryContainer: '#FFE0E2',
      onSecondaryContainer: '#4E0B0E',
      tertiaryContainer: orange[100],
      onTertiaryContainer: orange[900],
      surfaceDim: '#FDF2F2',
      surface: '#FFFFFF',
      surfaceContainer: '#F9E5E5',
      surfaceContainerHigh: '#F3D6D6',
      outline: '#DEC0C0',
      outlineVariant: '#F1DCDC',
      textPrimary: '#211818',
      textSecondary: '#5A4545',
    },
    dark: {
      primary: red[500],
      primaryHover: red[400],
      primaryActive: red[600],
      primaryLight: red[300],
      onPrimary: '#FFFFFF',
      secondary: pink[400],
      secondaryHover: pink[300],
      secondaryLight: pink[200],
      accentText: red[200],
      primaryContainer: '#6B1818',
      onPrimaryContainer: red[100],
      secondaryContainer: '#5C1E22',
      onSecondaryContainer: '#FFDAD9',
      tertiaryContainer: '#5C3114',
      onTertiaryContainer: orange[100],
      surfaceDim: '#1A1111',
      surface: '#241818',
      surfaceContainer: '#312121',
      surfaceContainerHigh: '#402B2B',
      outline: '#634343',
      outlineVariant: '#3B2727',
      textPrimary: '#F4E6E6',
      textSecondary: '#D4BABA',
    },
  },
  {
    id: 'orange',
    name: 'Оранжевый',
    light: {
      primary: orange[700],
      primaryHover: orange[800],
      primaryActive: orange[900],
      primaryLight: orange[500],
      onPrimary: '#FFFFFF',
      secondary: amber[800],
      secondaryHover: amber[900],
      secondaryLight: amber[600],
      primaryContainer: orange[100],
      onPrimaryContainer: '#4D2100',
      secondaryContainer: '#FFE4C4',
      onSecondaryContainer: '#4A2200',
      tertiaryContainer: yellow[100],
      onTertiaryContainer: '#4A3600',
      surfaceDim: '#FDF4EC',
      surface: '#FFFFFF',
      surfaceContainer: '#F9E9DC',
      surfaceContainerHigh: '#F2DCC9',
      outline: '#DEC6B2',
      outlineVariant: '#F0E1D4',
      textPrimary: '#211A14',
      textSecondary: '#5C4A3B',
    },
    dark: {
      primary: orange[600],
      primaryHover: orange[500],
      primaryActive: orange[700],
      primaryLight: orange[300],
      onPrimary: '#FFFFFF',
      secondary: amber[600],
      secondaryHover: amber[500],
      secondaryLight: amber[300],
      accentText: orange[200],
      primaryContainer: '#693400',
      onPrimaryContainer: orange[100],
      secondaryContainer: '#5C3312',
      onSecondaryContainer: '#FFE0B8',
      tertiaryContainer: '#57430B',
      onTertiaryContainer: yellow[100],
      surfaceDim: '#1A140E',
      surface: '#241C14',
      surfaceContainer: '#31271C',
      surfaceContainerHigh: '#403324',
      outline: '#63503C',
      outlineVariant: '#3B2F22',
      textPrimary: '#F4EAE0',
      textSecondary: '#D4C2B0',
    },
  },
  {
    id: 'yellow',
    name: 'Жёлтый',
    light: {
      primary: yellow[700],
      primaryHover: yellow[800],
      primaryActive: amber[800],
      primaryLight: yellow[500],
      onPrimary: '#1F1A00',
      secondary: amber[700],
      secondaryHover: amber[800],
      secondaryLight: amber[500],
      primaryContainer: yellow[100],
      onPrimaryContainer: '#3D3000',
      secondaryContainer: '#FFF3C4',
      onSecondaryContainer: '#3A2E00',
      tertiaryContainer: orange[100],
      onTertiaryContainer: '#4D2100',
      surfaceDim: '#FCF9EB',
      surface: '#FFFFFF',
      surfaceContainer: '#F7F1D8',
      surfaceContainerHigh: '#EFE7C4',
      outline: '#D9CE9E',
      outlineVariant: '#EDE6C7',
      textPrimary: '#211E10',
      textSecondary: '#595236',
    },
    dark: {
      primary: yellow[600],
      primaryHover: yellow[500],
      primaryActive: yellow[700],
      primaryLight: yellow[300],
      onPrimary: '#1F1A00',
      secondary: amber[500],
      secondaryHover: amber[400],
      secondaryLight: amber[300],
      accentText: yellow[200],
      primaryContainer: '#5E4B00',
      onPrimaryContainer: yellow[100],
      secondaryContainer: '#52430E',
      onSecondaryContainer: '#FFF2B8',
      tertiaryContainer: '#593310',
      onTertiaryContainer: orange[100],
      surfaceDim: '#19170D',
      surface: '#232013',
      surfaceContainer: '#302C1B',
      surfaceContainerHigh: '#3F3A23',
      outline: '#615A38',
      outlineVariant: '#383420',
      textPrimary: '#F3EFE0',
      textSecondary: '#D1CBB0',
    },
  },
  {
    id: 'green',
    name: 'Зелёный',
    light: {
      primary: green[700],
      primaryHover: green[800],
      primaryActive: green[900],
      primaryLight: green[500],
      onPrimary: '#FFFFFF',
      secondary: green[600],
      secondaryHover: green[700],
      secondaryLight: green[400],
      primaryContainer: green[100],
      onPrimaryContainer: green[900],
      secondaryContainer: '#D7F2DA',
      onSecondaryContainer: '#0F3814',
      tertiaryContainer: yellow[100],
      onTertiaryContainer: '#3D3000',
      surfaceDim: '#F0F7F1',
      surface: '#FFFFFF',
      surfaceContainer: '#E3F0E5',
      surfaceContainerHigh: '#D4E7D7',
      outline: '#B8CFB9',
      outlineVariant: '#D9E8DB',
      textPrimary: '#161F17',
      textSecondary: '#415443',
    },
    dark: {
      primary: green[600],
      primaryHover: green[500],
      primaryActive: green[700],
      primaryLight: green[400],
      onPrimary: '#FFFFFF',
      secondary: green[400],
      secondaryHover: green[300],
      secondaryLight: green[200],
      accentText: green[200],
      primaryContainer: '#154D1B',
      onPrimaryContainer: green[100],
      secondaryContainer: '#1E4A24',
      onSecondaryContainer: '#D4F5D8',
      tertiaryContainer: '#4E4410',
      onTertiaryContainer: yellow[100],
      surfaceDim: '#0F1710',
      surface: '#162218',
      surfaceContainer: '#1F2F22',
      surfaceContainerHigh: '#293E2D',
      outline: '#3F5E45',
      outlineVariant: '#253829',
      textPrimary: '#E3EFE4',
      textSecondary: '#B8CFB9',
    },
  },
  {
    id: 'blue',
    name: 'Синий',
    light: {
      primary: blue[700],
      primaryHover: blue[800],
      primaryActive: blue[900],
      primaryLight: blue[500],
      onPrimary: '#FFFFFF',
      secondary: indigo[500],
      secondaryHover: indigo[600],
      secondaryLight: indigo[300],
      primaryContainer: blue[100],
      onPrimaryContainer: blue[900],
      secondaryContainer: '#D4EAFF',
      onSecondaryContainer: '#072B59',
      tertiaryContainer: deepPurple[100],
      onTertiaryContainer: deepPurple[900],
      surfaceDim: '#EFF5FC',
      surface: '#FFFFFF',
      surfaceContainer: '#E2EDF9',
      surfaceContainerHigh: '#D2E3F5',
      outline: '#B4C9E0',
      outlineVariant: '#D8E5F3',
      textPrimary: '#151B24',
      textSecondary: '#414F63',
    },
    dark: {
      primary: blue[600],
      primaryHover: blue[500],
      primaryActive: blue[700],
      primaryLight: blue[400],
      onPrimary: '#FFFFFF',
      secondary: blue[400],
      secondaryHover: blue[300],
      secondaryLight: blue[200],
      accentText: blue[200],
      primaryContainer: '#0F3D75',
      onPrimaryContainer: blue[100],
      secondaryContainer: '#153F6E',
      onSecondaryContainer: '#D4EAFF',
      tertiaryContainer: '#36236B',
      onTertiaryContainer: deepPurple[100],
      surfaceDim: '#0D141E',
      surface: '#141E2C',
      surfaceContainer: '#1D2B3F',
      surfaceContainerHigh: '#273A54',
      outline: '#3B5373',
      outlineVariant: '#223247',
      textPrimary: '#E3ECF7',
      textSecondary: '#B4C6DE',
    },
  },
  {
    id: 'indigo',
    name: 'Индиго',
    light: {
      primary: indigo[600],
      primaryHover: indigo[700],
      primaryActive: indigo[800],
      primaryLight: indigo[400],
      onPrimary: '#FFFFFF',
      secondary: deepPurple[500],
      secondaryHover: deepPurple[600],
      secondaryLight: deepPurple[300],
      primaryContainer: indigo[100],
      onPrimaryContainer: indigo[900],
      secondaryContainer: '#DFE3FF',
      onSecondaryContainer: '#141D5C',
      tertiaryContainer: blue[100],
      onTertiaryContainer: blue[900],
      surfaceDim: '#F0F2FA',
      surface: '#FFFFFF',
      surfaceContainer: '#E4E8F6',
      surfaceContainerHigh: '#D6DCF0',
      outline: '#BCC4DE',
      outlineVariant: '#DCE0F0',
      textPrimary: '#171926',
      textSecondary: '#474C66',
    },
    dark: {
      primary: indigo[500],
      primaryHover: indigo[400],
      primaryActive: indigo[600],
      primaryLight: indigo[300],
      onPrimary: '#FFFFFF',
      secondary: deepPurple[400],
      secondaryHover: deepPurple[300],
      secondaryLight: deepPurple[200],
      accentText: indigo[200],
      primaryContainer: '#222D75',
      onPrimaryContainer: indigo[100],
      secondaryContainer: '#26306B',
      onSecondaryContainer: '#DCE1FF',
      tertiaryContainer: '#143A6B',
      onTertiaryContainer: blue[100],
      surfaceDim: '#10121D',
      surface: '#171A29',
      surfaceContainer: '#21253B',
      surfaceContainerHigh: '#2B314D',
      outline: '#3E4668',
      outlineVariant: '#262C44',
      textPrimary: '#E8ECF8',
      textSecondary: '#B5BDD9',
    },
  },
  {
    id: 'purple',
    name: 'Фиолетовый',
    light: {
      primary: deepPurple[600],
      primaryHover: deepPurple[700],
      primaryActive: deepPurple[800],
      primaryLight: deepPurple[400],
      onPrimary: '#FFFFFF',
      secondary: pink[500],
      secondaryHover: pink[600],
      secondaryLight: pink[300],
      primaryContainer: deepPurple[100],
      onPrimaryContainer: deepPurple[900],
      secondaryContainer: '#E9DDFF',
      onSecondaryContainer: '#29125E',
      tertiaryContainer: pink[100],
      onTertiaryContainer: pink[900],
      surfaceDim: '#F4F0FA',
      surface: '#FFFFFF',
      surfaceContainer: '#EAE3F6',
      surfaceContainerHigh: '#DDD3F0',
      outline: '#C5B9DC',
      outlineVariant: '#E3DCF0',
      textPrimary: '#1C1826',
      textSecondary: '#4E4663',
    },
    dark: {
      primary: deepPurple[500],
      primaryHover: deepPurple[400],
      primaryActive: deepPurple[600],
      primaryLight: deepPurple[300],
      onPrimary: '#FFFFFF',
      secondary: deepPurple[300],
      secondaryHover: deepPurple[200],
      secondaryLight: deepPurple[100],
      accentText: deepPurple[200],
      primaryContainer: '#3B1F78',
      onPrimaryContainer: deepPurple[100],
      secondaryContainer: '#3C276E',
      onSecondaryContainer: '#EAE0FF',
      tertiaryContainer: '#611D40',
      onTertiaryContainer: pink[100],
      surfaceDim: '#14111E',
      surface: '#1C172B',
      surfaceContainer: '#27203D',
      surfaceContainerHigh: '#342B52',
      outline: '#4D4073',
      outlineVariant: '#2E2647',
      textPrimary: '#EDE7F7',
      textSecondary: '#C4B9DB',
    },
  },
  {
    id: 'pink',
    name: 'Розовый',
    light: {
      primary: pink[600],
      primaryHover: pink[700],
      primaryActive: pink[800],
      primaryLight: pink[400],
      onPrimary: '#FFFFFF',
      secondary: deepPurple[500],
      secondaryHover: deepPurple[600],
      secondaryLight: deepPurple[300],
      primaryContainer: pink[100],
      onPrimaryContainer: pink[900],
      secondaryContainer: '#FFD9E8',
      onSecondaryContainer: '#590A2D',
      tertiaryContainer: deepPurple[100],
      onTertiaryContainer: deepPurple[900],
      surfaceDim: '#FCF0F5',
      surface: '#FFFFFF',
      surfaceContainer: '#F7E3EC',
      surfaceContainerHigh: '#F0D3E0',
      outline: '#DAB8C7',
      outlineVariant: '#F0DBE4',
      textPrimary: '#24171D',
      textSecondary: '#5E4450',
    },
    dark: {
      primary: pink[500],
      primaryHover: pink[400],
      primaryActive: pink[600],
      primaryLight: pink[300],
      onPrimary: '#FFFFFF',
      secondary: pink[300],
      secondaryHover: pink[200],
      secondaryLight: pink[100],
      accentText: pink[200],
      primaryContainer: '#6E133C',
      onPrimaryContainer: pink[100],
      secondaryContainer: '#5E1B3B',
      onSecondaryContainer: '#FFD9E9',
      tertiaryContainer: '#3B1F78',
      onTertiaryContainer: deepPurple[100],
      surfaceDim: '#1B1016',
      surface: '#261720',
      surfaceContainer: '#36202D',
      surfaceContainerHigh: '#472B3C',
      outline: '#694059',
      outlineVariant: '#3F2635',
      textPrimary: '#F5E6EE',
      textSecondary: '#D6B8C8',
    },
  },
]

export function getPalettePreset(id?: PaletteId | null): PalettePreset {
  return COLOR_PALETTES.find((p) => p.id === id) ?? COLOR_PALETTES.find((p) => p.id === 'indigo')!
}

export interface SurfaceTokens {
  surfaceDim: string
  surface: string
  surfaceContainer: string
  surfaceContainerHigh: string
  primaryContainer: string
  onPrimaryContainer: string
  secondaryContainer: string
  onSecondaryContainer: string
  tertiaryContainer: string
  onTertiaryContainer: string
  warnContainer: string
  onWarnContainer: string
  outline: string
  outlineVariant: string
  authPanelBg: string
  authPanelAccent: string
}

let activePaletteId: PaletteId = 'indigo'

export function getSurfaceTokens(mode: 'light' | 'dark', paletteId: PaletteId = activePaletteId): SurfaceTokens {
  const preset = getPalettePreset(paletteId)
  if (mode === 'dark') {
    const p = preset.dark
    return {
      surfaceDim: p.surfaceDim,
      surface: p.surface,
      surfaceContainer: p.surfaceContainer,
      surfaceContainerHigh: p.surfaceContainerHigh,
      primaryContainer: p.primaryContainer,
      onPrimaryContainer: p.onPrimaryContainer,
      secondaryContainer: p.secondaryContainer,
      onSecondaryContainer: p.onSecondaryContainer,
      tertiaryContainer: p.tertiaryContainer,
      onTertiaryContainer: p.onTertiaryContainer,
      warnContainer: '#3D2B00',
      onWarnContainer: amber[200],
      outline: p.outline,
      outlineVariant: p.outlineVariant,
      authPanelBg: p.primaryContainer,
      authPanelAccent: p.accentText,
    }
  }
  const p = preset.light
  return {
    surfaceDim: p.surfaceDim,
    surface: p.surface,
    surfaceContainer: p.surfaceContainer,
    surfaceContainerHigh: p.surfaceContainerHigh,
    primaryContainer: p.primaryContainer,
    onPrimaryContainer: p.onPrimaryContainer,
    secondaryContainer: p.secondaryContainer,
    onSecondaryContainer: p.onSecondaryContainer,
    tertiaryContainer: p.tertiaryContainer,
    onTertiaryContainer: p.onTertiaryContainer,
    warnContainer: amber[50],
    onWarnContainer: amber[900],
    outline: p.outline,
    outlineVariant: p.outlineVariant,
    authPanelBg: p.primary,
    authPanelAccent: p.primaryContainer,
  }
}

const NO_SHADOWS = Array(25).fill('none') as Shadows

export function buildTheme(mode: 'light' | 'dark', paletteId: PaletteId = 'indigo'): Theme {
  activePaletteId = paletteId
  const preset = getPalettePreset(paletteId)
  const s = getSurfaceTokens(mode, paletteId)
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
        contrastText: '#FFFFFF',
      },
      info: {
        main: isLight ? blue[700] : blue[300],
        contrastText: isLight ? '#FFFFFF' : blue[900],
      },
      success: {
        main: isLight ? green[700] : green[300],
      },
      warning: {
        main: isLight ? orange[800] : orange[300],
      },
      error: {
        main: isLight ? red[700] : red[300],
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
          html: { height: '100%' },
          body: {
            height: '100%',
            backgroundColor: s.surfaceDim,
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
            borderRadius: 4,
            padding: '1px 4px',
            fontWeight: 500,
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
          },
        },
      },
      MuiButton: {
        defaultProps: {
          disableElevation: true,
        },
        styleOverrides: {
          root: {
            borderRadius: 9999,
            boxShadow: 'none',
            paddingLeft: 18,
            paddingRight: 18,
            transition: 'background-color 0.14s ease, border-color 0.14s ease, color 0.14s ease',
            '&:hover': { boxShadow: 'none' },
            '&:active': { boxShadow: 'none' },
          },
          sizeSmall: {
            height: 32,
            paddingLeft: 14,
            paddingRight: 14,
            fontSize: '0.8125rem',
          },
          sizeMedium: {
            height: 38,
            fontSize: '0.875rem',
          },
          sizeLarge: {
            height: 46,
            paddingLeft: 24,
            paddingRight: 24,
            fontSize: '0.9375rem',
          },
          containedPrimary: {
            backgroundColor: p.primary,
            color: p.onPrimary,
            '&:hover': {
              backgroundColor: p.primaryHover,
            },
            '&:active': {
              backgroundColor: p.primaryActive,
            },
          },
          containedSecondary: {
            backgroundColor: p.secondary,
            color: '#FFFFFF',
            '&:hover': {
              backgroundColor: p.secondaryHover,
            },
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
            '&:hover': {
              backgroundColor: s.surfaceContainer,
            },
          },
          textPrimary: {
            color: isLight ? p.primary : darkAccentText,
            '&:hover': {
              backgroundColor: s.surfaceContainer,
            },
          },
          textInherit: {
            '&:hover': {
              backgroundColor: s.surfaceContainer,
            },
          },
        },
      },
      MuiIconButton: {
        styleOverrides: {
          root: {
            borderRadius: 9999,
            transition: 'background-color 0.12s ease, color 0.12s ease',
            '&:hover': {
              backgroundColor: s.surfaceContainerHigh,
            },
          },
        },
      },
      MuiToggleButtonGroup: {
        styleOverrides: {
          root: {
            borderRadius: 9999,
            border: `1px solid ${s.outline}`,
            overflow: 'hidden',
          },
          grouped: {
            border: 'none',
            borderRadius: 0,
            padding: '5px 12px',
            color: p.textSecondary,
            '&.Mui-selected': {
              backgroundColor: s.secondaryContainer,
              color: s.onSecondaryContainer,
              '&:hover': {
                backgroundColor: s.secondaryContainer,
              },
            },
            '&:hover': {
              backgroundColor: s.surfaceContainer,
            },
          },
        },
      },
      MuiOutlinedInput: {
        styleOverrides: {
          root: {
            borderRadius: 12,
            backgroundColor: s.surface,
            '& .MuiOutlinedInput-notchedOutline': {
              borderColor: s.outline,
            },
            '&:hover .MuiOutlinedInput-notchedOutline': {
              borderColor: p.textSecondary,
            },
            '&.Mui-focused .MuiOutlinedInput-notchedOutline': {
              borderColor: p.primary,
              borderWidth: 2,
            },
            '&:not(.MuiInputBase-multiline):not(.MuiInputBase-sizeSmall)': {
              height: 48,
            },
            '&.MuiInputBase-sizeSmall:not(.MuiInputBase-multiline)': {
              height: 40,
            },
          },
          multiline: {
            padding: '12px 14px',
          },
          input: {
            padding: '12px 14px',
          },
          inputMultiline: {
            padding: 0,
          },
          inputSizeSmall: {
            padding: '8px 12px',
          },
        },
      },
      MuiInputLabel: {
        styleOverrides: {
          outlined: {
            '&:not(.MuiInputLabel-shrink):not(.MuiInputLabel-sizeSmall)': {
              transform: 'translate(14px, 13px) scale(1)',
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
            borderRadius: 20,
            border: `1px solid ${s.outlineVariant}`,
            boxShadow: 'none',
          },
        },
      },
      MuiMenu: {
        styleOverrides: {
          paper: {
            borderRadius: 14,
            border: `1px solid ${s.outlineVariant}`,
            boxShadow: 'none',
            marginTop: 6,
          },
        },
      },
      MuiChip: {
        styleOverrides: {
          root: {
            borderRadius: 8,
            fontWeight: 500,
            overflow: 'hidden',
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
          },
          body: {
            borderBottomColor: s.outlineVariant,
          },
        },
      },
      MuiTableRow: {
        styleOverrides: {
          root: {
            '&.MuiTableRow-hover:hover': {
              backgroundColor: s.surfaceDim,
            },
            '&.Mui-selected': {
              backgroundColor: s.secondaryContainer,
              '&:hover': {
                backgroundColor: s.secondaryContainer,
              },
            },
          },
        },
      },
      MuiTab: {
        styleOverrides: {
          root: {
            textTransform: 'none',
            fontWeight: 500,
            minHeight: 44,
            borderRadius: 10,
          },
        },
      },
      MuiTabs: {
        styleOverrides: {
          indicator: {
            height: 3,
            borderRadius: '3px 3px 0 0',
          },
        },
      },
      MuiTooltip: {
        styleOverrides: {
          tooltip: {
            borderRadius: 8,
            fontSize: '0.75rem',
            backgroundColor: p.textPrimary,
            color: isLight ? '#FFFFFF' : s.surfaceDim,
          },
        },
      },
      MuiListItemButton: {
        styleOverrides: {
          root: {
            borderRadius: 9999,
            '&:hover': {
              backgroundColor: s.surfaceContainerHigh,
            },
            '&.Mui-selected': {
              backgroundColor: s.secondaryContainer,
              color: s.onSecondaryContainer,
              fontWeight: 600,
              '& .MuiListItemIcon-root': {
                color: s.onSecondaryContainer,
              },
              '&:hover': {
                backgroundColor: s.secondaryContainer,
              },
            },
          },
        },
      },
      MuiSnackbarContent: {
        styleOverrides: {
          root: {
            borderRadius: 14,
            boxShadow: 'none',
            backgroundColor: isLight ? p.textPrimary : s.surfaceContainerHigh,
            color: '#FFFFFF',
            border: `1px solid ${s.outlineVariant}`,
          },
        },
      },
    },
  })
}
