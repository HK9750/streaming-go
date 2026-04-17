import type { AuthPayload, Video } from './types'

const API_BASE = (import.meta.env.VITE_API_URL as string | undefined)?.replace(/\/$/, '') ?? 'http://localhost:8080'
const TOKEN_KEY = 'streamforge.token'

export function getStoredToken(): string {
  return localStorage.getItem(TOKEN_KEY) ?? ''
}

export function setStoredToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearStoredToken(): void {
  localStorage.removeItem(TOKEN_KEY)
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers)
  const token = getStoredToken()
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers,
  })

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: string } | null
    throw new Error(body?.error ?? `request failed with status ${response.status}`)
  }

  return (await response.json()) as T
}

export async function register(email: string, password: string): Promise<AuthPayload> {
  return request<AuthPayload>('/v1/auth/register', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ email, password }),
  })
}

export async function login(email: string, password: string): Promise<AuthPayload> {
  return request<AuthPayload>('/v1/auth/login', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ email, password }),
  })
}

export async function me(): Promise<{ user: AuthPayload['user'] }> {
  return request<{ user: AuthPayload['user'] }>('/v1/auth/me')
}

export async function listVideos(): Promise<{ videos: Video[] }> {
  return request<{ videos: Video[] }>('/v1/videos')
}

export async function getVideo(videoID: string): Promise<{ video: Video }> {
  return request<{ video: Video }>(`/v1/videos/${videoID}`)
}

export async function uploadVideo(file: File, title: string): Promise<{ video: Video }> {
	const form = new FormData()
	form.set('video', file)
	form.set('title', title)

  return request<{ video: Video }>('/v1/videos/upload', {
    method: 'POST',
    body: form,
	})
}

export function uploadVideoWithProgress(
	file: File,
	title: string,
	onProgress: (percentage: number) => void,
): Promise<{ video: Video }> {
	const form = new FormData()
	form.set('video', file)
	form.set('title', title)

	return new Promise((resolve, reject) => {
		const xhr = new XMLHttpRequest()
		xhr.open('POST', `${API_BASE}/v1/videos/upload`)

		const token = getStoredToken()
		if (token) {
			xhr.setRequestHeader('Authorization', `Bearer ${token}`)
		}

		xhr.upload.onprogress = (event) => {
			if (!event.lengthComputable || event.total === 0) {
				return
			}
			const percentage = Math.round((event.loaded / event.total) * 100)
			onProgress(percentage)
		}

		xhr.onerror = () => {
			reject(new Error('upload failed due to network issue'))
		}

		xhr.onload = () => {
			let body: { error?: string; video?: Video } = {}
			try {
				body = JSON.parse(xhr.responseText || '{}') as { error?: string; video?: Video }
			} catch {
				body = {}
			}
			if (xhr.status < 200 || xhr.status >= 300 || !body.video) {
				reject(new Error(body.error ?? `upload failed with status ${xhr.status}`))
				return
			}

			onProgress(100)
			resolve({ video: body.video })
		}

		xhr.send(form)
	})
}

export function apiURL(path: string): string {
  if (!path) {
    return API_BASE
  }

  if (path.startsWith('http://') || path.startsWith('https://')) {
    return path
  }

  return `${API_BASE}${path.startsWith('/') ? path : `/${path}`}`
}
