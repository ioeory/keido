import type { PresetThemeStyle } from '@/lib/themeCustom'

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
  id: PresetThemeStyle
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
      background: '#f6f8f6',
      surface: '#ffffff',
      border: '#e4e8e4',
      prompt: '#16a34a',
      command: '#1c1917',
      string: '#15803d',
      palette: ['#0c0f0c', '#14532d', '#16a34a', '#22c55e', '#4ade80', '#78716c', '#ffffff', '#dc2626'],
    },
    dark: {
      background: '#0c0f0c',
      surface: '#141814',
      border: '#2a332a',
      prompt: '#4ade80',
      command: '#e7e5e4',
      string: '#4ade80',
      palette: ['#0c0f0c', '#14532d', '#22c55e', '#4ade80', '#6ee7b7', '#a8a29e', '#e7e5e4', '#f87171'],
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
      prompt: '#db2777',
      command: '#18181b',
      string: '#059669',
      palette: ['#18181b', '#fce7f3', '#db2777', '#f472b6', '#71717a', '#e4e4e7', '#ffffff', '#dc2626'],
    },
    dark: {
      background: '#09090b',
      surface: '#18181b',
      border: '#3f3f46',
      prompt: '#f472b6',
      command: '#fafafa',
      string: '#34d399',
      palette: ['#09090b', '#500724', '#18181b', '#f472b6', '#db2777', '#a1a1aa', '#fafafa', '#f87171'],
    },
  },
  {
    id: 'ocean',
    labelKey: 'theme.ocean',
    descKey: 'theme.oceanDesc',
    fontSample: 'sans',
    light: {
      background: '#f8fafc',
      surface: '#ffffff',
      border: '#e2e8f0',
      prompt: '#0284c7',
      command: '#0f172a',
      string: '#059669',
      palette: ['#0f172a', '#e2e8f0', '#0284c7', '#38bdf8', '#64748b', '#94a3b8', '#ffffff', '#dc2626'],
    },
    dark: {
      background: '#0f172a',
      surface: '#1e293b',
      border: '#334155',
      prompt: '#38bdf8',
      command: '#f1f5f9',
      string: '#34d399',
      palette: ['#0f172a', '#1e293b', '#334155', '#0284c7', '#38bdf8', '#94a3b8', '#f1f5f9', '#f87171'],
    },
  },
  {
    id: 'tokyo-night',
    labelKey: 'theme.tokyoNight',
    descKey: 'theme.tokyoNightDesc',
    fontSample: 'mono',
    light: {
      background: '#eef0f4',
      surface: '#ffffff',
      border: '#d8dbe8',
      prompt: '#3d59a1',
      command: '#2d3142',
      string: '#485e30',
      palette: ['#2d3142', '#d8dbe8', '#3d59a1', '#7aa2f7', '#64748b', '#eef0f4', '#ffffff', '#c64343'],
    },
    dark: {
      background: '#1a1b26',
      surface: '#24283b',
      border: '#414868',
      prompt: '#7aa2f7',
      command: '#d5d6e2',
      string: '#9ece6a',
      palette: ['#1a1b26', '#24283b', '#414868', '#7aa2f7', '#bb9af7', '#7a849c', '#d5d6e2', '#f7768e'],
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
