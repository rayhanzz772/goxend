import { useEffect, useRef, useState } from 'react'

import { transferContentURL, type Transfer } from '../lib/api'
import { useDevicesStore } from '../store/devices'
import { useTransfersStore } from '../store/transfers'

function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`
  const units = ['KiB', 'MiB', 'GiB']
  let v = n / 1024
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(v >= 100 ? 0 : 1)} ${units[i]}`
}

const STATUS_LABEL: Record<Transfer['status'], string> = {
  pending: 'Waiting for recipient',
  accepted: 'Accepted — ready to upload',
  transferring: 'Transferring',
  completed: 'Completed',
  rejected: 'Rejected',
  cancelled: 'Cancelled',
  failed: 'Failed',
}

export default function TransferPanel({ isHost }: { isHost: boolean }) {
  const { transfers, progress, files, uploadingID, error, fetchTransfers, sendFile, setFile, accept, reject, cancel, uploadNow } =
    useTransfersStore()
  const devices = useDevicesStore((s) => s.devices)
  const me = useDevicesStore((s) => s.me)
  const actorID = isHost ? 'host' : (me?.id ?? '')

  const [recipientID, setRecipientID] = useState('')
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [confirmID, setConfirmID] = useState<string | null>(null)
  const repickRefs = useRef<Record<string, HTMLInputElement | null>>({})

  useEffect(() => {
    void fetchTransfers()
  }, [fetchTransfers])

  const effectiveRecipientID = recipientID || devices[0]?.id || ''

  const incoming = transfers.filter((t) => t.recipient_id === actorID && t.status === 'pending')
  const outgoingAccepted = transfers.filter((t) => t.sender_id === actorID && t.status === 'accepted')
  const active = transfers.filter((t) => t.status === 'transferring')
  const finished = transfers.filter((t) =>
    ['completed', 'failed', 'rejected', 'cancelled'].includes(t.status),
  )

  const renderRow = (t: Transfer) => {
    const p = progress[t.id]
    const pct = p ? Math.min(100, p.percentage) : t.status === 'completed' ? 100 : 0
    const isSender = t.sender_id === actorID
    const isRecipient = t.recipient_id === actorID
    const showBar = t.status === 'transferring' || uploadingID === t.id
    return (
      <li key={t.id} className="py-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="min-w-0">
            <p className="truncate font-medium">{t.file_name}</p>
            <p className="text-xs text-neutral-500">
              {formatBytes(t.file_size)} · {STATUS_LABEL[t.status]}
              {t.failure_reason ? ` · ${t.failure_reason}` : ''}
            </p>
            {t.status === 'completed' && t.sha256 && (
              <p className="font-mono text-[11px] text-neutral-600">sha256 {t.sha256.slice(0, 16)}…</p>
            )}
          </div>
          <div className="flex flex-wrap items-center gap-2 text-sm">
            {t.status === 'pending' && isRecipient && (
              <>
                <button onClick={() => void accept(t.id)} className="rounded-md bg-white px-3 py-1 font-medium text-neutral-900 hover:bg-neutral-200">
                  Accept
                </button>
                <button onClick={() => setConfirmID(t.id)} className="rounded-md bg-neutral-800 px-3 py-1 text-red-300 hover:bg-neutral-700">
                  Reject
                </button>
              </>
            )}
            {t.status === 'accepted' && isSender && (
              <>
                {files[t.id] ? (
                  <button
                    onClick={() => void uploadNow(t.id)}
                    disabled={uploadingID === t.id}
                    className="rounded-md bg-white px-3 py-1 font-medium text-neutral-900 hover:bg-neutral-200 disabled:opacity-50"
                  >
                    {uploadingID === t.id ? 'Uploading…' : 'Upload file'}
                  </button>
                ) : (
                  <>
                    <input
                      type="file"
                      className="hidden"
                      ref={(el) => {
                        repickRefs.current[t.id] = el
                      }}
                      onChange={(e) => {
                        const f = e.target.files?.[0]
                        if (f) {
                          setFile(t.id, f)
                          void uploadNow(t.id)
                        }
                      }}
                    />
                    <button
                      onClick={() => repickRefs.current[t.id]?.click()}
                      className="rounded-md bg-white px-3 py-1 font-medium text-neutral-900 hover:bg-neutral-200"
                    >
                      Select file to upload
                    </button>
                  </>
                )}
              </>
            )}
            {t.status === 'completed' && isRecipient && (
              <a
                href={transferContentURL(t.id)}
                download={t.file_name}
                className="rounded-md bg-white px-3 py-1 font-medium text-neutral-900 hover:bg-neutral-200"
              >
                Download
              </a>
            )}
            {(t.status === 'pending' || t.status === 'accepted' || t.status === 'transferring') && (
              <button onClick={() => setConfirmID(t.id)} className="rounded-md bg-neutral-800 px-3 py-1 text-red-300 hover:bg-neutral-700">
                Cancel
              </button>
            )}
          </div>
        </div>
        {confirmID === t.id && (
          <div className="mt-2 flex items-center gap-2 text-sm">
            <span className="text-red-300">{t.status === 'pending' && isRecipient ? 'Reject this transfer?' : 'Cancel this transfer?'}</span>
            <button
              onClick={() => {
                void (t.status === 'pending' && isRecipient ? reject(t.id) : cancel(t.id))
                setConfirmID(null)
              }}
              className="rounded-md bg-red-500 px-3 py-1 font-medium text-white hover:bg-red-400"
            >
              Yes
            </button>
            <button onClick={() => setConfirmID(null)} className="rounded-md bg-neutral-700 px-3 py-1 hover:bg-neutral-600">
              No
            </button>
          </div>
        )}
        {showBar && (
          <div className="mt-2">
            <div className="h-2 overflow-hidden rounded-full bg-neutral-800">
              <div className="h-full bg-emerald-400 transition-all" style={{ width: `${pct}%` }} />
            </div>
            <p className="mt-1 text-xs text-neutral-500">
              {p ? `${formatBytes(p.bytes)} / ${formatBytes(p.total)} · ` : ''}
              {Math.round(pct)}%
            </p>
          </div>
        )}
        {t.status === 'failed' && isSender && files[t.id] && (
          <button
            onClick={() => void sendFile(t.recipient_id, files[t.id])}
            className="mt-2 rounded-md bg-neutral-800 px-3 py-1 text-sm text-neutral-200 hover:bg-neutral-700"
          >
            Retry with same file
          </button>
        )}
        {t.status === 'failed' && (
          <p className="mt-1 text-xs text-neutral-500">
            The recipient must accept the retry again. If no file is kept, re-select it above and send anew.
          </p>
        )}
      </li>
    )
  }

  const section = (title: string, rows: Transfer[]) =>
    rows.length > 0 && (
      <section key={title} className="mt-6 rounded-2xl border border-neutral-800 bg-neutral-900 p-6">
        <h2 className="text-lg font-medium">{title}</h2>
        <ul className="mt-2 divide-y divide-neutral-800">{rows.map(renderRow)}</ul>
      </section>
    )

  return (
    <>
      <section className="mt-6 rounded-2xl border border-neutral-800 bg-neutral-900 p-6">
        <h2 className="text-lg font-medium">Send a file</h2>
        <div className="mt-3 flex flex-wrap items-center gap-3">
          {isHost ? (
            <select
              value={effectiveRecipientID}
              onChange={(e) => setRecipientID(e.target.value)}
              className="rounded-lg border border-neutral-700 bg-neutral-950 px-3 py-2 text-sm"
            >
              {devices.length === 0 && <option value="">No paired devices</option>}
              {devices.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.name} ({d.platform})
                </option>
              ))}
            </select>
          ) : (
            <span className="text-sm text-neutral-400">To: Windows host</span>
          )}
          <input
            type="file"
            onChange={(e) => setSelectedFile(e.target.files?.[0] ?? null)}
            className="text-sm text-neutral-300 file:mr-3 file:rounded-md file:border-0 file:bg-neutral-800 file:px-3 file:py-2 file:text-sm file:text-neutral-100 hover:file:bg-neutral-700"
          />
          <button
            disabled={!selectedFile || (isHost && !effectiveRecipientID) || (!isHost && !actorID)}
            onClick={() => {
              if (!selectedFile) return
              void sendFile(isHost ? effectiveRecipientID : 'host', selectedFile)
              setSelectedFile(null)
            }}
            className="rounded-lg bg-white px-4 py-2 text-sm font-medium text-neutral-900 hover:bg-neutral-200 disabled:opacity-50"
          >
            Send request
          </button>
        </div>
        {error && <p className="mt-3 rounded-lg bg-red-950/60 px-3 py-2 text-sm text-red-300">{error}</p>}
      </section>

      {section('Incoming requests', incoming)}
      {section('Accepted — upload pending', outgoingAccepted)}
      {section('Active transfers', active)}
      {section('History', finished)}
      {transfers.length === 0 && (
        <p className="mt-6 text-center text-sm text-neutral-500">No transfers yet.</p>
      )}
    </>
  )
}
