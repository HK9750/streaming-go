import { Link } from '@tanstack/react-router'

import { clearSession } from '../lib/session'
import { useSession } from '../hooks/useSession'

export function TopNav() {
  const session = useSession()

  return (
    <header className="top-nav glass">
      <div className="brand">
        <span className="brand-logo">SF</span>
        <div>
          <h1>StreamForge</h1>
          <p>Go-powered adaptive video pipeline</p>
        </div>
      </div>

      <nav className="nav-links">
        {session.token ? (
          <>
            <Link to="/" className="nav-link" activeProps={{ className: 'nav-link nav-link-active' }}>
              Library
            </Link>
            <Link to="/upload" className="nav-link" activeProps={{ className: 'nav-link nav-link-active' }}>
              Upload
            </Link>
            <button
              type="button"
              className="ghost-button"
              onClick={() => {
                clearSession()
              }}
            >
              Sign out
            </button>
          </>
        ) : (
          <Link to="/auth" className="nav-link" activeProps={{ className: 'nav-link nav-link-active' }}>
            Sign in
          </Link>
        )}
      </nav>
    </header>
  )
}
