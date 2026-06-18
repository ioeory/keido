export function mediaUrl(url: string): string {
  if (!url) return url
  try {
    const u = new URL(url, window.location.origin)
    if (u.pathname.startsWith('/media/')) {
      return u.pathname + u.search
    }
  } catch {
    /* relative path */
  }
  if (url.startsWith('/media/')) return url
  return url
}
