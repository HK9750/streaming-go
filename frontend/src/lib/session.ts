import { clearStoredToken, getStoredToken, setStoredToken } from './api'
import type { User } from './types'

const USER_KEY = 'streamforge.user'

function getStoredUser(): User | null {
  const raw = localStorage.getItem(USER_KEY)
  if (!raw) {
    return null
  }

  try {
    return JSON.parse(raw) as User
  } catch {
    localStorage.removeItem(USER_KEY)
    return null
  }
}

function setStoredUser(user: User): void {
  localStorage.setItem(USER_KEY, JSON.stringify(user))
}

function clearStoredUser(): void {
  localStorage.removeItem(USER_KEY)
}

export interface SessionState {
  token: string
  user: User | null
}

type Listener = (state: SessionState) => void

const listeners = new Set<Listener>()
let state: SessionState = {
  token: getStoredToken(),
  user: getStoredUser(),
}

function emit(): void {
  listeners.forEach((listener) => listener(state))
}

export function getSession(): SessionState {
  return state
}

export function subscribeSession(listener: Listener): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function setSession(token: string, user: User): void {
  setStoredToken(token)
  setStoredUser(user)
  state = { token, user }
  emit()
}

export function clearSession(): void {
  clearStoredToken()
  clearStoredUser()
  state = { token: '', user: null }
  emit()
}
