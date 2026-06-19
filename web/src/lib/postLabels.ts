import type { Post } from '@/types'

export function postTypeLabelKey(type: Post['type']): 'post.article' | 'post.meme' {
  return type === 'meme' ? 'post.meme' : 'post.article'
}

export function postStatusLabelKey(status: string | undefined): 'post.published' | 'post.draft' {
  return status === 'published' ? 'post.published' : 'post.draft'
}

export function deleteConfirmKey(type: Post['type']): 'post.deleteConfirmNote' | 'post.deleteConfirmArticle' {
  return type === 'meme' ? 'post.deleteConfirmNote' : 'post.deleteConfirmArticle'
}
