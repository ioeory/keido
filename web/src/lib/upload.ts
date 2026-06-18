import { api } from '@/lib/api'

export function clipboardImageFile(e: ClipboardEvent): File | null {
  const items = e.clipboardData?.items
  if (!items) return null
  for (const item of items) {
    if (item.type.startsWith('image/')) {
      return item.getAsFile()
    }
  }
  return null
}

export async function uploadAuthorImage(file: File): Promise<string> {
  const res = await api.upload(file, 'author')
  return res.url
}
