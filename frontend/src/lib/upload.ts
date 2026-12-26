import { ApiError, transferContentURL, type Transfer } from './api'

interface Envelope<T> {
  success: boolean
  message: string
  data: T
  error?: { code: string }
}

const active = new Map<string, XMLHttpRequest>()

export function abortUpload(id: string): void {
  active.get(id)?.abort()
}

// uploadContent PUTs the raw file via XMLHttpRequest (fetch cannot report upload progress).
export function uploadContent(
  id: string,
  file: File,
  onProgress: (loaded: number, total: number) => void,
): Promise<Transfer> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    active.set(id, xhr)
    xhr.open('PUT', transferContentURL(id))
    xhr.withCredentials = true
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(e.loaded, e.total)
    }
    xhr.onload = () => {
      active.delete(id)
      let body: Envelope<Transfer> | null = null
      try {
        body = JSON.parse(xhr.responseText) as Envelope<Transfer>
      } catch {
        body = null
      }
      if (xhr.status >= 200 && xhr.status < 300 && body?.success) {
        resolve(body.data)
      } else {
        reject(
          new ApiError(
            xhr.status,
            body?.error?.code ?? 'INTERNAL_SERVER_ERROR',
            body?.message ?? `upload failed: ${xhr.status}`,
          ),
        )
      }
    }
    xhr.onerror = () => {
      active.delete(id)
      reject(new ApiError(0, 'NETWORK_ERROR', 'network error during upload'))
    }
    xhr.onabort = () => {
      active.delete(id)
      reject(new ApiError(0, 'CANCELLED', 'upload cancelled'))
    }
    xhr.send(file)
  })
}
