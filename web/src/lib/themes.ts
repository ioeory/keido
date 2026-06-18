import type { ThemeStyle } from '@/stores/app'

export type ResolvedTheme = 'light' | 'dark'

export interface ThemePreviewColors {
  background: string
  surface: string
  border: string
  prompt: string
  command: string
  string: string
  palette: string[]
}

export interface ThemeDefinition {
  id: ThemeStyle
  labelKey: string
  descKey: string
  fontSample: 'mono' | 'sans' | 'hand'
  light: ThemePreviewColors
  dark: ThemePreviewColors
}

export const THEME_DEFINITIONS: ThemeDefinition[] = [
  {
    id: 'terminal',
    labelKey: 'theme.terminal',
    descKey: 'theme.terminalDesc',
    fontSample: 'mono',
    light: {
      background: '#f0fdf4',
      surface: '#ecfdf5',
      border: '#86efac',
      prompt: '#16a34a',
      command: '#052e16',
      string: '#15803d',
      palette: ['#0a0f0a', '#14532d', '#16a34a', '#22c55e', '#4ade80', '#86efac', '#052e16', '#dc2626'],
    },
    dark: {
      background: '#0a0f0a',
      surface: '#0f1a0f',
      border: '#14532d',
      prompt: '#4ade80',
      command: '#d1fae5',
      string: '#22c55e',
      palette: ['#0a0f0a', '#052e16', '#14532d', '#22c55e', '#4ade80', '#6b9e7a', '#d1fae5', '#f87171'],
    },
  },
  {
    id: 'classic',
    labelKey: 'theme.classic',
    descKey: 'theme.classicDesc',
    fontSample: 'hand',
    light: {
      background: '#fafafa',
      surface: '#ffffff',
      border: '#e4e4e7',
      prompt: '#ec4899',
      command: '#18181b',
      string: '#059669',
      palette: ['#09090b', '#fce7f3', '#ec4899', '#f472b6', '#71717a', '#e4e4e7', '#ffffff', '#dc2626'],
    },
    dark: {
      background: '#09090b',
      surface: '#18181b',
      border: '#27272a',
      prompt: '#f472b6',
      command: '#fafafa',
      string: '#34d399',
      palette: ['#09090b', '#500724', '#18181b', '#f472b6', '#ec4899', '#a1a1aa', '#fafafa', '#f87171'],
    },
  },
  {
    id: 'ocean',
    labelKey: 'theme.ocean',
    descKey: 'theme.oceanDesc',
    fontSample: 'sans',
    light: {
      background: '#f0f9ff',
      surface: '#ffffff',
      border: '#bae6fd',
      prompt: '#0284c7',
      command: '#0c4a6e',
      string: '#059669',
      palette: ['#0c1929', '#e0f2fe', '#0284c7', '#38bdf8', '#7dd3fc', '#64748b', '#ffffff', '#dc2626'],
    },
    dark: {
      background: '#0c1929',
      surface: '#0f2744',
      border: '#1e3a5f',
      prompt: '#38bdf8',
      command: '#e0f2fe',
      string: '#34d399',
      palette: ['#0c1929', '#0c4a6e', '#1e3a5f', '#0284c7', '#38bdf8', '#94a3b8', '#e0f2fe', '#f87171'],
    },
  },
  {
    id: 'tokyo-night',
    labelKey: 'theme.tokyoNight',
    descKey: 'theme.tokyoNightDesc',
    fontSample: 'mono',
    light: {
      background: '#e6e7ed',
      surface: '#d5d6db',
      border: '#969cbd',
      prompt: '#7847bd',
      command: '#343b58',
      string: '#485e30',
      palette: ['#343b58', '#969cbd', '#346bd3', '#7847bd', '#6172a0', '#d5d6db', '#e6e7ed', '#c64343'],
    },
    dark: {
      background: '#1a1b26',
      surface: '#24283b',
      border: '#414868',
      prompt: '#bb9af7',
      command: '#c0caf5',
      string: '#9ece6a',
      palette: ['#1a1b26', '#24283b', '#414868', '#7aa2f7', '#bb9af7', '#565f89', '#c0caf5', '#f7768e'],
    },
  },
]

export function getThemePreview(def: ThemeDefinition, mode: ResolvedTheme): ThemePreviewColors {
  return mode === 'dark' ? def.dark : def.light
}

export function resolvePreviewMode(
  themeMode: 'light' | 'dark' | 'system',
): ResolvedTheme {
  if (themeMode === 'system') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  return themeMode
}
