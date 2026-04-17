import { Outlet, createRootRoute, createRoute } from '@tanstack/react-router'

import { TopNav } from '../components/TopNav'
import { AuthPage } from './screens/AuthPage'
import { HomePage } from './screens/HomePage'
import { UploadPage } from './screens/UploadPage'
import { VideoPage } from './screens/VideoPage'

const rootRoute = createRootRoute({
  component: () => (
    <div className="app-shell">
      <TopNav />
      <main className="page-shell">
        <Outlet />
      </main>
    </div>
  ),
})

const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: HomePage,
})

const uploadRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/upload',
  component: UploadPage,
})

const authRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/auth',
  component: AuthPage,
})

const videoRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/videos/$videoId',
  component: VideoPage,
})

export const routeTree = rootRoute.addChildren([homeRoute, uploadRoute, authRoute, videoRoute])
