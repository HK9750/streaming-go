import { useQuery } from '@tanstack/react-query'
import { useParams } from '@tanstack/react-router'

import { VideoPlayer } from '../../components/VideoPlayer'
import { apiURL, getVideo } from '../../lib/api'
import { useSession } from '../../hooks/useSession'

export function VideoPage() {
  const { videoId } = useParams({ from: '/videos/$videoId' })
  const session = useSession()

  const videoQuery = useQuery({
    queryKey: ['video', videoId],
    queryFn: () => getVideo(videoId),
    enabled: Boolean(session.token),
    refetchInterval: (query) => {
      const status = query.state.data?.video.status
      if (!status) {
        return 3_000
      }
      return status === 'ready' || status === 'failed' ? false : 3_000
    },
  })

  if (!session.token) {
    return (
      <section className="panel">
        <h2>Authentication required</h2>
        <p>Please sign in to view this stream.</p>
      </section>
    )
  }

  if (videoQuery.isLoading) {
    return (
      <section className="panel">
        <p>Loading video...</p>
      </section>
    )
  }

  if (videoQuery.error || !videoQuery.data) {
    return (
      <section className="panel">
        <p className="error-text">{videoQuery.error?.message ?? 'video not found'}</p>
      </section>
    )
  }

  const video = videoQuery.data.video

  return (
    <section className="panel video-detail-panel">
      <div className="panel-head">
        <h2>{video.title}</h2>
        <p className="status-chip" data-status={video.status}>
          {video.status}
        </p>
      </div>

      {video.status === 'ready' && video.master_url ? (
        <VideoPlayer
          src={apiURL(video.master_url)}
          poster={video.thumbnail_url ? apiURL(video.thumbnail_url) : undefined}
          title={video.title}
        />
      ) : (
        <p className="meta-text">Transcoding in progress. This page refreshes automatically.</p>
      )}

      <dl className="video-meta-grid">
        <dt>Duration</dt>
        <dd>{video.duration_sec ? `${Math.round(video.duration_sec)} seconds` : 'N/A'}</dd>

        <dt>Master path</dt>
        <dd>{video.master_path || 'N/A'}</dd>

        <dt>Renditions</dt>
        <dd>{video.renditions.length ? video.renditions.map((rendition) => rendition.name).join(', ') : 'N/A'}</dd>
      </dl>

      {video.error_message ? <p className="error-text">{video.error_message}</p> : null}
    </section>
  )
}
