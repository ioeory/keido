import type { PresetThemeStyle } from '@/lib/themeCustom'

export interface ThemeFontStacks {
  heading: string
  body: string
  mono: string
}

export const PRESET_FONTS: Record<PresetThemeStyle, ThemeFontStacks> = {
  terminal: {
    heading: '"JetBrains Mono", ui-monospace, monospace',
    body: '"Quicksand", system-ui, sans-serif',
    mono: '"JetBrains Mono", ui-monospace, monospace',
  },
  classic: {
    heading: '"Caveat", cursive',
    body: '"Quicksand", system-ui, sans-serif',
    mono: '"JetBrains Mono", ui-monospace, monospace',
  },
  ocean: {
    heading: '"Quicksand", system-ui, sans-serif',
    body: '"Quicksand", system-ui, sans-serif',
    mono: '"JetBrains Mono", ui-monospace, monospace',
  },
  'tokyo-night': {
    heading: '"JetBrains Mono", ui-monospace, monospace',
    body: '"Quicksand", system-ui, sans-serif',
    mono: '"JetBrains Mono", ui-monospace, monospace',
  },
}

export function applyFontStacks(root: HTMLElement, fonts: ThemeFontStacks) {
  root.style.setProperty('--font-heading', fonts.heading)
  root.style.setProperty('--font-body', fonts.body)
  root.style.setProperty('--font-mono', fonts.mono)
}

export function applyPresetFonts(root: HTMLElement, style: PresetThemeStyle) {
  applyFontStacks(root, PRESET_FONTS[style])
}

export function clearFontOverrides(root: HTMLElement) {
  root.style.removeProperty('--font-heading')
  root.style.removeProperty('--font-body')
  root.style.removeProperty('--font-mono')
}
