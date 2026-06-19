import type { ResolvedTheme } from '@/lib/themes'
import { applyPresetFonts, clearFontOverrides, PRESET_FONTS, applyFontStacks } from '@/lib/themeFonts'

export type PresetThemeStyle = 'terminal' | 'classic' | 'ocean' | 'tokyo-night'
export type ThemeStyle = PresetThemeStyle | 'custom'

export interface ThemeTokens {
  primary: string
  accent: string
  background: string
  foreground: string
  muted: string
  border: string
  surface: string
  accentSoft: string
  danger: string
  success: string
  ring: string
}

export interface CustomThemeConfig {
  /** Preset used as starting point / reset target */
  baseStyle: PresetThemeStyle
  light: ThemeTokens
  dark: ThemeTokens
  cursorBlink: boolean
  monoFont: boolean
}

export const PRESET_STYLES: PresetThemeStyle[] = ['terminal', 'classic', 'ocean', 'tokyo-night']

export const TOKEN_FIELDS: { key: keyof ThemeTokens; labelKey: string }[] = [
  { key: 'accent', labelKey: 'theme.tokenAccent' },
  { key: 'background', labelKey: 'theme.tokenBackground' },
  { key: 'foreground', labelKey: 'theme.tokenForeground' },
  { key: 'surface', labelKey: 'theme.tokenSurface' },
  { key: 'border', labelKey: 'theme.tokenBorder' },
  { key: 'muted', labelKey: 'theme.tokenMuted' },
  { key: 'accentSoft', labelKey: 'theme.tokenAccentSoft' },
  { key: 'primary', labelKey: 'theme.tokenPrimary' },
  { key: 'danger', labelKey: 'theme.tokenDanger' },
  { key: 'success', labelKey: 'theme.tokenSuccess' },
  { key: 'ring', labelKey: 'theme.tokenRing' },
]

const CSS_VAR_MAP: Record<keyof ThemeTokens, string> = {
  primary: '--keido-primary',
  accent: '--keido-accent',
  background: '--keido-background',
  foreground: '--keido-foreground',
  muted: '--keido-muted',
  border: '--keido-border',
  surface: '--keido-surface',
  accentSoft: '--keido-accent-soft',
  danger: '--keido-danger',
  success: '--keido-success',
  ring: '--keido-ring',
}

export const PRESET_THEME_TOKENS: Record<PresetThemeStyle, Record<ResolvedTheme, ThemeTokens>> = {
  terminal: {
    light: {
      primary: '#1c1917',
      accent: '#16a34a',
      background: '#f6f8f6',
      foreground: '#1c1917',
      muted: '#78716c',
      border: '#e4e8e4',
      surface: '#ffffff',
      accentSoft: '#ecfdf5',
      danger: '#dc2626',
      success: '#15803d',
      ring: '#16a34a',
    },
    dark: {
      primary: '#e7e5e4',
      accent: '#4ade80',
      background: '#0c0f0c',
      foreground: '#e7e5e4',
      muted: '#a8a29e',
      border: '#2a332a',
      surface: '#141814',
      accentSoft: '#14532d',
      danger: '#f87171',
      success: '#4ade80',
      ring: '#22c55e',
    },
  },
  classic: {
    light: {
      primary: '#18181b',
      accent: '#db2777',
      background: '#fafafa',
      foreground: '#18181b',
      muted: '#71717a',
      border: '#e4e4e7',
      surface: '#ffffff',
      accentSoft: '#fce7f3',
      danger: '#dc2626',
      success: '#059669',
      ring: '#ec4899',
    },
    dark: {
      primary: '#fafafa',
      accent: '#f472b6',
      background: '#09090b',
      foreground: '#fafafa',
      muted: '#a1a1aa',
      border: '#3f3f46',
      surface: '#18181b',
      accentSoft: '#500724',
      danger: '#f87171',
      success: '#34d399',
      ring: '#f472b6',
    },
  },
  ocean: {
    light: {
      primary: '#0f172a',
      accent: '#0284c7',
      background: '#f8fafc',
      foreground: '#0f172a',
      muted: '#64748b',
      border: '#e2e8f0',
      surface: '#ffffff',
      accentSoft: '#f0f9ff',
      danger: '#dc2626',
      success: '#059669',
      ring: '#0284c7',
    },
    dark: {
      primary: '#f1f5f9',
      accent: '#38bdf8',
      background: '#0f172a',
      foreground: '#f1f5f9',
      muted: '#94a3b8',
      border: '#334155',
      surface: '#1e293b',
      accentSoft: '#0c4a6e',
      danger: '#f87171',
      success: '#34d399',
      ring: '#38bdf8',
    },
  },
  'tokyo-night': {
    light: {
      primary: '#2d3142',
      accent: '#3d59a1',
      background: '#eef0f4',
      foreground: '#2d3142',
      muted: '#64748b',
      border: '#d8dbe8',
      surface: '#ffffff',
      accentSoft: '#e8ecff',
      danger: '#c64343',
      success: '#485e30',
      ring: '#3d59a1',
    },
    dark: {
      primary: '#d5d6e2',
      accent: '#7aa2f7',
      background: '#1a1b26',
      foreground: '#d5d6e2',
      muted: '#7a849c',
      border: '#414868',
      surface: '#24283b',
      accentSoft: '#292e42',
      danger: '#f7768e',
      success: '#9ece6a',
      ring: '#7aa2f7',
    },
  },
}

export function presetDefaults(style: PresetThemeStyle): CustomThemeConfig {
  const preset = PRESET_THEME_TOKENS[style]
  const cursorBlinkPresets: PresetThemeStyle[] = ['terminal', 'tokyo-night']
  return {
    baseStyle: style,
    light: { ...preset.light },
    dark: { ...preset.dark },
    cursorBlink: cursorBlinkPresets.includes(style),
    monoFont: false,
  }
}

export function cloneCustomTheme(config: CustomThemeConfig): CustomThemeConfig {
  return {
    baseStyle: config.baseStyle,
    light: { ...config.light },
    dark: { ...config.dark },
    cursorBlink: config.cursorBlink,
    monoFont: config.monoFont,
  }
}

export function parseCustomTheme(raw: string | undefined | null): CustomThemeConfig | null {
  if (!raw) return null
  try {
    const data = JSON.parse(raw) as CustomThemeConfig
    if (!data?.light || !data?.dark || !data.baseStyle) return null
    if (!PRESET_THEME_TOKENS[data.baseStyle as PresetThemeStyle]) return null
    return cloneCustomTheme(data)
  } catch {
    return null
  }
}

export function serializeCustomTheme(config: CustomThemeConfig): string {
  return JSON.stringify(config)
}

export function applyCustomTokens(root: HTMLElement, tokens: ThemeTokens) {
  for (const [key, cssVar] of Object.entries(CSS_VAR_MAP) as [keyof ThemeTokens, string][]) {
    const value = tokens[key]
    if (value) root.style.setProperty(cssVar, value)
  }
}

export function clearCustomTokens(root: HTMLElement) {
  for (const cssVar of Object.values(CSS_VAR_MAP)) {
    root.style.removeProperty(cssVar)
  }
}

export function applyCustomThemeOptions(root: HTMLElement, config: CustomThemeConfig | null) {
  if (config?.cursorBlink) {
    root.setAttribute('data-theme-cursor', 'true')
  } else {
    root.removeAttribute('data-theme-cursor')
  }

  if (!config) {
    clearFontOverrides(root)
    return
  }

  if (config.monoFont) {
    applyFontStacks(root, PRESET_FONTS.terminal)
  } else {
    applyPresetFonts(root, config.baseStyle)
  }
}

export function tokensForMode(config: CustomThemeConfig, mode: ResolvedTheme): ThemeTokens {
  return mode === 'dark' ? config.dark : config.light
}
