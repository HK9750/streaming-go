import { useEffect, useState } from 'react'

import { getSession, subscribeSession } from '../lib/session'

export function useSession() {
  const [session, setSessionState] = useState(getSession)

  useEffect(() => subscribeSession(setSessionState), [])

  return session
}
