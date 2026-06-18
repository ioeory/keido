export type UserRole = 'admin' | 'author' | 'member'

export interface User {
  id: number
  username: string
  display_name: string
  role: UserRole
  created_at?: string
}

export interface Post {
  id: number
  type: 'article' | 'meme'
  title: string
  slug: string
  body?: string
  excerpt: string
  cover_image: string
  author_id?: number
  author_username?: string
  author_display_name?: string
  status?: string
  visibility?: string
  tags: string[] | string
  created_at: string
  updated_at?: string
  published_at?: string | null
}

export interface PostListResponse {
  posts: Post[]
  total: number
  page: number
  total_pages: number
}

export interface Comment {
  id: number
  post_id: number
  parent_id?: number | null
  author_name: string
  author_user_id?: number | null
  body: string
  is_approved: boolean
  created_at: string
  children?: Comment[]
}

export interface PostAnnotation {
  id: number
  post_id: number
  user_id: number
  quote: string
  body: string
  created_at: string
  updated_at: string
}

export interface Task {
  id: number
  title: string
  description: string
  status: 'todo' | 'doing' | 'done'
  priority: 'low' | 'medium' | 'high'
  owner_id: number
  post_id?: number | null
  due_date?: string | null
  created_at: string
  updated_at: string
}

export interface MediaItem {
  id: number
  storage_key: string
  mime_type: string
  width?: number | null
  height?: number | null
  size: number
  uploader_id: number
  post_id?: number | null
  created_at: string
  url: string
}

export interface Invite {
  id: number
  code: string
  created_by: number
  expires_at: string
  used_at?: string | null
  used_by?: number | null
  created_at: string
}

export interface PublicSettings {
  site_name: string
  site_tagline: string
}

export interface ApiErrorBody {
  error: {
    code: string
    message: string
  }
}

export class ApiError extends Error {
  code: string
  status: number
  visibility?: string

  constructor(message: string, code: string, status: number, visibility?: string) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.visibility = visibility
  }
}
