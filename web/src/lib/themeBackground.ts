import { mediaUrl } from '@/lib/mediaUrl'

export interface ThemeBackgroundConfig {
  /** When false, settings are kept but the image is not applied. */
  enabled: boolean
  imageUrl: string
  /** Theme background color overlay on the image (0 = image only, 1 = solid theme bg). */
  overlayOpacity: number
}

export const THEME_BG_OVERLAY_DEFAULT = 0.82
export const THEME_BG_OVERLAY_MIN = 0.35
export const THEME_BG_OVERLAY_MAX = 0.95

const STORAGE_KEY = 'keido-theme-background'

export function normalizeOverlayOpacity(value: unknown): number {
  const n = typeof value === 'number' ? value : Number(value)
  if (!Number.isFinite(n)) return THEME_BG_OVERLAY_DEFAULT
  return Math.min(THEME_BG_OVERLAY_MAX, Math.max(THEME_BG_OVERLAY_MIN, n))
}

export function parseThemeBackground(raw: string | undefined | null): ThemeBackgroundConfig | null {
  if (!raw) return null
  try {
    const data = JSON.parse(raw) as Partial<ThemeBackgroundConfig>
    const imageUrl = typeof data.imageUrl === 'string' ? data.imageUrl.trim() : ''
    if (!imageUrl) return null
    const enabled =
      typeof data.enabled === 'boolean' ? data.enabled : true
    return {
      enabled,
      imageUrl,
      overlayOpacity: normalizeOverlayOpacity(data.overlayOpacity),
    }
  } catch {
    return null
  }
}

export function serializeThemeBackground(config: ThemeBackgroundConfig | null): string {
  if (!config?.imageUrl) return ''
  return JSON.stringify({
    enabled: config.enabled,
    imageUrl: config.imageUrl,
    overlayOpacity: normalizeOverlayOpacity(config.overlayOpacity),
  })
}

export function loadThemeBackgroundFromStorage(): ThemeBackgroundConfig | null {
  return parseThemeBackground(localStorage.getItem(STORAGE_KEY))
}

export function saveThemeBackgroundToStorage(config: ThemeBackgroundConfig | null) {
  if (!config?.imageUrl) {
    localStorage.removeItem(STORAGE_KEY)
    return
  }
  localStorage.setItem(STORAGE_KEY, serializeThemeBackground(config))
}

export function isThemeBackgroundActive(config: ThemeBackgroundConfig | null): config is ThemeBackgroundConfig {
  return Boolean(config?.enabled && config.imageUrl)
}

export function applyThemeBackground(root: HTMLElement, config: ThemeBackgroundConfig | null) {
  if (!isThemeBackgroundActive(config)) {
    root.removeAttribute('data-bg-image')
    root.style.removeProperty('--keido-bg-image')
    root.style.removeProperty('--keido-bg-overlay')
    return
  }

  const url = mediaUrl(config.imageUrl)
  root.setAttribute('data-bg-image', 'true')
  root.style.setProperty('--keido-bg-image', `url("${url.replace(/"/g, '%22')}")`)
  root.style.setProperty('--keido-bg-overlay', String(normalizeOverlayOpacity(config.overlayOpacity)))
}

export function clearThemeBackground(root: HTMLElement) {
  applyThemeBackground(root, null)
}
