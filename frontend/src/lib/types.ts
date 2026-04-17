export type VideoStatus = 'uploaded' | 'queued' | 'processing' | 'ready' | 'failed'

export interface User {
  id: string
  email: string
  created_at: string
}

export interface Rendition {
  name: string
  width: number
  height: number
  bandwidth: number
  codec: string
  playlist_path: string
}

export interface Video {
  id: string
  title: string
  status: VideoStatus
  source_path: string
  master_path: string
  thumbnail_path: string
  duration_sec: number
  error_message: string
  renditions: Rendition[]
  master_url: string
  thumbnail_url: string
  created_at: string
  updated_at: string
}

export interface AuthPayload {
  token: string
  user: User
}
