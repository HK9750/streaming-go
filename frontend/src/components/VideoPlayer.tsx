import {
  MediaCommunitySkin,
  MediaOutlet,
  MediaPlayer,
  MediaPoster,
} from '@vidstack/react'

interface VideoPlayerProps {
  src: string
  poster?: string
  title?: string
}

export function VideoPlayer({ src, poster, title = 'StreamForge video' }: VideoPlayerProps) {
  return (
    <div className="video-player-shell">
      <MediaPlayer
        className="video-player"
        title={title}
        src={src}
        viewType="video"
        streamType="on-demand"
        aspectRatio={16 / 9}
        crossOrigin
        playsinline
      >
        <MediaOutlet />
        {poster ? <MediaPoster className="video-poster" src={poster} alt={title} /> : null}
        <MediaCommunitySkin />
      </MediaPlayer>
    </div>
  )
}
