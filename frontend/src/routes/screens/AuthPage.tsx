import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { FormEvent, useState } from 'react'

import { login, register } from '../../lib/api'
import { setSession } from '../../lib/session'

type AuthMode = 'login' | 'register'

export function AuthPage() {
  const [mode, setMode] = useState<AuthMode>('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const navigate = useNavigate()

  const mutation = useMutation({
    mutationFn: async () => {
      if (mode === 'register') {
        return register(email, password)
      }
      return login(email, password)
    },
    onSuccess: (payload) => {
      setSession(payload.token, payload.user)
      navigate({ to: '/' })
    },
  })

  const onSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    mutation.mutate()
  }

  return (
    <section className="panel auth-panel">
      <div className="panel-head">
        <h2>{mode === 'login' ? 'Welcome back' : 'Create account'}</h2>
        <p>Sign in to upload videos and watch adaptive streams.</p>
      </div>

      <form onSubmit={onSubmit} className="auth-form">
        <label>
          <span>Email</span>
          <input
            required
            type="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            placeholder="you@example.com"
          />
        </label>

        <label>
          <span>Password</span>
          <input
            required
            minLength={8}
            type="password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            placeholder="Minimum 8 characters"
          />
        </label>

        {mutation.error ? <p className="error-text">{mutation.error.message}</p> : null}

        <button type="submit" className="primary-button" disabled={mutation.isPending}>
          {mutation.isPending ? 'Working...' : mode === 'login' ? 'Sign in' : 'Create account'}
        </button>
      </form>

      <button
        type="button"
        className="ghost-button"
        onClick={() => setMode((current) => (current === 'login' ? 'register' : 'login'))}
      >
        {mode === 'login' ? 'Need an account? Register' : 'Already have an account? Login'}
      </button>
    </section>
  )
}
