import type { ResolvedTheme } from '@/lib/themes'

export type CodeTheme =
  | 'tokyo-night'
  | 'monokai'
  | 'nord'
  | 'github'
  | 'one-dark'
  | 'terminal'

export interface CodeThemeDefinition {
  id: CodeTheme
  labelKey: string
  descKey: string
  /** md-editor-v3 codeTheme prop */
  editorTheme: string
  hljs: Record<ResolvedTheme, () => Promise<unknown>>
  /** Prose accent samples for picker preview */
  preview: Record<ResolvedTheme, { bg: string; keyword: string; string: string; func: string; comment: string }>
}

export const CODE_THEME_DEFINITIONS: CodeThemeDefinition[] = [
  {
    id: 'tokyo-night',
    labelKey: 'codeTheme.tokyoNight',
    descKey: 'codeTheme.tokyoNightDesc',
    editorTheme: 'tokyo-night-dark',
    hljs: {
      dark: () => import('highlight.js/styles/tokyo-night-dark.min.css'),
      light: () => import('highlight.js/styles/tokyo-night-light.min.css'),
    },
    preview: {
      dark: { bg: '#1a1b26', keyword: '#bb9af7', string: '#9ece6a', func: '#7aa2f7', comment: '#565f89' },
      light: { bg: '#e6e7ed', keyword: '#7847bd', string: '#485e30', func: '#346bd3', comment: '#969cbd' },
    },
  },
  {
    id: 'monokai',
    labelKey: 'codeTheme.monokai',
    descKey: 'codeTheme.monokaiDesc',
    editorTheme: 'monokai',
    hljs: {
      dark: () => import('highlight.js/styles/monokai.min.css'),
      light: () => import('highlight.js/styles/github.min.css'),
    },
    preview: {
      dark: { bg: '#272822', keyword: '#f92672', string: '#e6db74', func: '#a6e22e', comment: '#75715e' },
      light: { bg: '#f6f8fa', keyword: '#cf222e', string: '#0a3069', func: '#8250df', comment: '#6e7781' },
    },
  },
  {
    id: 'nord',
    labelKey: 'codeTheme.nord',
    descKey: 'codeTheme.nordDesc',
    editorTheme: 'nord',
    hljs: {
      dark: () => import('highlight.js/styles/nord.min.css'),
      light: () => import('highlight.js/styles/github.min.css'),
    },
    preview: {
      dark: { bg: '#2e3440', keyword: '#81a1c1', string: '#a3be8c', func: '#88c0d0', comment: '#616e88' },
      light: { bg: '#f6f8fa', keyword: '#0550ae', string: '#0a3069', func: '#8250df', comment: '#6e7781' },
    },
  },
  {
    id: 'github',
    labelKey: 'codeTheme.github',
    descKey: 'codeTheme.githubDesc',
    editorTheme: 'github',
    hljs: {
      dark: () => import('highlight.js/styles/github-dark.min.css'),
      light: () => import('highlight.js/styles/github.min.css'),
    },
    preview: {
      dark: { bg: '#0d1117', keyword: '#ff7b72', string: '#a5d6ff', func: '#d2a8ff', comment: '#8b949e' },
      light: { bg: '#ffffff', keyword: '#cf222e', string: '#0a3069', func: '#8250df', comment: '#6e7781' },
    },
  },
  {
    id: 'one-dark',
    labelKey: 'codeTheme.oneDark',
    descKey: 'codeTheme.oneDarkDesc',
    editorTheme: 'atom-one-dark',
    hljs: {
      dark: () => import('highlight.js/styles/atom-one-dark.min.css'),
      light: () => import('highlight.js/styles/atom-one-light.min.css'),
    },
    preview: {
      dark: { bg: '#282c34', keyword: '#c678dd', string: '#98c379', func: '#61afef', comment: '#5c6370' },
      light: { bg: '#fafafa', keyword: '#a626a4', string: '#50a14f', func: '#4078f2', comment: '#a0a1a7' },
    },
  },
  {
    id: 'terminal',
    labelKey: 'codeTheme.terminal',
    descKey: 'codeTheme.terminalDesc',
    editorTheme: 'monokai',
    hljs: {
      dark: () => import('highlight.js/styles/monokai-sublime.min.css'),
      light: () => import('highlight.js/styles/github.min.css'),
    },
    preview: {
      dark: { bg: '#0a0f0a', keyword: '#4ade80', string: '#bbf7d0', func: '#22c55e', comment: '#6b9e7a' },
      light: { bg: '#ecfdf5', keyword: '#15803d', string: '#166534', func: '#16a34a', comment: '#3f6212' },
    },
  },
]

export const CODE_THEME_IDS = CODE_THEME_DEFINITIONS.map((d) => d.id)

export function getCodeThemeDef(id: CodeTheme): CodeThemeDefinition {
  return CODE_THEME_DEFINITIONS.find((d) => d.id === id) ?? CODE_THEME_DEFINITIONS[0]
}

export function editorCodeTheme(id: CodeTheme, mode: ResolvedTheme): string {
  const def = getCodeThemeDef(id)
  if (id === 'tokyo-night') {
    return mode === 'dark' ? 'tokyo-night-dark' : 'tokyo-night-light'
  }
  if (id === 'one-dark') {
    return mode === 'dark' ? 'atom-one-dark' : 'atom-one-light'
  }
  if (id === 'github') {
    return mode === 'dark' ? 'github-dark' : 'github'
  }
  return def.editorTheme
}

let hljsLoadToken = 0

export async function loadCodeThemeStyles(id: CodeTheme, mode: ResolvedTheme): Promise<void> {
  const token = ++hljsLoadToken
  const def = getCodeThemeDef(id)
  await def.hljs[mode]()
  if (token !== hljsLoadToken) return
}
