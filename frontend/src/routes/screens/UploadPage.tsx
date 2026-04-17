import { useMutation, useQueryClient } from '@tanstack/react-query'
import { FormEvent, useState } from 'react'
import { useNavigate } from '@tanstack/react-router'

import { uploadVideoWithProgress } from '../../lib/api'
import { useSession } from '../../hooks/useSession'

export function UploadPage() {
  const session = useSession()
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const [file, setFile] = useState<File | null>(null)
  const [title, setTitle] = useState('')
  const [progress, setProgress] = useState(0)

  const mutation = useMutation({
    mutationFn: async () => {
      if (!file) {
        throw new Error('video file is required')
      }
      return uploadVideoWithProgress(file, title, setProgress)
    },
    onSuccess: async (result) => {
      await queryClient.invalidateQueries({ queryKey: ['videos'] })
      navigate({ to: '/videos/$videoId', params: { videoId: result.video.id } })
    },
  })

  const onSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setProgress(0)
    mutation.mutate()
  }

  if (!session.token) {
    return (
      <section className="panel">
        <h2>Authentication required</h2>
        <p>Please sign in before uploading videos.</p>
      </section>
    )
  }

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Upload video</h2>
        <p>Supported formats: MP4, MOV, MKV, WEBM, AVI.</p>
      </div>

      <form onSubmit={onSubmit} className="upload-form">
        <label>
          <span>Title</span>
          <input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Optional title" />
        </label>

        <label>
          <span>Video file</span>
          <input
            required
            type="file"
            accept="video/mp4,video/quicktime,video/x-matroska,video/webm,video/x-msvideo"
            onChange={(event) => setFile(event.target.files?.[0] ?? null)}
          />
        </label>

        <div className="progress-shell" aria-live="polite">
          <div className="progress-bar" style={{ width: `${progress}%` }} />
        </div>
        <p className="meta-text">Upload progress: {progress}%</p>

        {mutation.error ? <p className="error-text">{mutation.error.message}</p> : null}

        <button className="primary-button" type="submit" disabled={mutation.isPending}>
          {mutation.isPending ? 'Uploading...' : 'Upload and Transcode'}
        </button>
      </form>
    </section>
  )
}
