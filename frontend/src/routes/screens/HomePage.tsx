import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'

import { listVideos } from '../../lib/api'
import { useSession } from '../../hooks/useSession'

export function HomePage() {
  const session = useSession()

  const videosQuery = useQuery({
    queryKey: ['videos', session.user?.id],
    queryFn: listVideos,
    enabled: Boolean(session.token),
    refetchInterval: (query) => {
      const videos = query.state.data?.videos ?? []
      const hasPending = videos.some((video) => video.status !== 'ready' && video.status !== 'failed')
      return hasPending ? 4000 : false
    },
  })

  if (!session.token) {
    return (
      <section className="panel">
        <h2>Start streaming in minutes</h2>
        <p>Register or sign in, upload your first video, and watch multi-quality HLS output.</p>
        <Link to="/auth" className="primary-button as-link">
          Continue to Auth
        </Link>
      </section>
    )
  }

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Your library</h2>
        <p>Track transcoding progress and open each video player view.</p>
      </div>

      {videosQuery.isLoading ? <p>Loading videos...</p> : null}
      {videosQuery.error ? <p className="error-text">{videosQuery.error.message}</p> : null}

      <div className="video-grid">
        {videosQuery.data?.videos.length ? (
          videosQuery.data.videos.map((video) => (
            <article key={video.id} className="video-card">
              <div className="video-card-body">
                <h3>{video.title}</h3>
                <p className="status-chip" data-status={video.status}>
                  {video.status}
                </p>
                <p className="meta-text">Duration: {video.duration_sec ? `${Math.round(video.duration_sec)} sec` : 'N/A'}</p>
                {video.error_message ? <p className="error-text">{video.error_message}</p> : null}
              </div>

              <Link to="/videos/$videoId" params={{ videoId: video.id }} className="ghost-button as-link">
                Open Player
              </Link>
            </article>
          ))
        ) : (
          <p className="meta-text">No videos yet. Upload one to start your pipeline.</p>
        )}
      </div>
    </section>
  )
}
