import type { Post } from '@/types'

export function authorLabel(post: Pick<Post, 'author_display_name' | 'author_username'>): string {
  if (post.author_display_name) return post.author_display_name
  if (post.author_username) return post.author_username
  return ''
}

export function authorInitial(post: Pick<Post, 'author_display_name' | 'author_username'>): string {
  const label = authorLabel(post)
  return label ? label.charAt(0).toUpperCase() : '?'
}
