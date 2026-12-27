import type { VariantProps } from 'class-variance-authority'
import { ArrowDownToLine, ArrowUpFromLine, Check, CircleAlert, Download, RotateCcw, Send, Trash2, Upload, X } from 'lucide-react'
import { useEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react'

import { Alert, AlertDescription } from '../components/ui/alert'
import { Badge, type badgeVariants } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card, CardDescription, CardHeader, CardTitle } from '../components/ui/card'
import { Input } from '../components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../components/ui/tabs'
import { transferContentURL, type Transfer } from '../lib/api'
import { formatBytes, formatDateTimeShort } from '../lib/format'
import { useDevicesStore } from '../store/devices'
import { useTransfersStore } from '../store/transfers'
import Confirm from './Confirm'

const STATUS_LABEL: Record<Transfer['status'], string> = {
  pending: 'Waiting for recipient',
  accepted: 'Accepted, ready to upload',
  transferring: 'Transferring',
  completed: 'Completed',
  rejected: 'Rejected',
  cancelled: 'Cancelled',
  failed: 'Failed',
}

type BadgeVariant = NonNullable<VariantProps<typeof badgeVariants>['variant']>

const STATUS_VARIANT: Record<Transfer['status'], BadgeVariant> = {
  pending: 'orange',
  accepted: 'blue',
  transferring: 'blue',
  completed: 'paper',
  rejected: 'ink',
  cancelled: 'muted',
  failed: 'ink',
}

const TERMINAL = ['completed', 'failed', 'rejected', 'cancelled']

export interface TransferPanelParts {
  sendCard: ReactNode
  listCard: ReactNode
}

export default function TransferPanel({
  isHost,
  children,
}: {
  isHost: boolean
  children?: (parts: TransferPanelParts) => ReactNode
}) {
  const { transfers, progress, files, uploadingID, error, fetchTransfers, sendFile, setFile, accept, reject, cancel, clearHistory, uploadNow } =
    useTransfersStore()
  const devices = useDevicesStore((s) => s.devices)
  const me = useDevicesStore((s) => s.me)
  const actorID = isHost ? 'host' : (me?.id ?? '')

  const [recipientID, setRecipientID] = useState('')
  const [selectedFiles, setSelectedFiles] = useState<File[]>([])
  const fileInputRef = useRef<HTMLInputElement>(null)
  const clearSelectedFiles = () => {
    setSelectedFiles([])
    if (fileInputRef.current) fileInputRef.current.value = ''
  }
  const [tab, setTab] = useState('active')
  const repickRefs = useRef<Record<string, HTMLInputElement | null>>({})

  useEffect(() => {
    void fetchTransfers()
  }, [fetchTransfers])

  const effectiveRecipientID = recipientID || devices[0]?.id || ''

  const peerName = (id: string) =>
    id === 'host' ? 'Windows host' : (devices.find((d) => d.id === id)?.name ?? 'Removed device')

  const incoming = transfers.filter((t) => t.recipient_id === actorID && t.status === 'pending')
  const outgoingAccepted = transfers.filter((t) => t.sender_id === actorID && t.status === 'accepted')
  const active = transfers.filter((t) => t.status === 'transferring')
  const finished = transfers.filter((t) => TERMINAL.includes(t.status))
  const activeCount = incoming.length + outgoingAccepted.length + active.length

  const renderRow = (t: Transfer, history: boolean) => {
    const p = progress[t.id]
    const pct = p ? Math.min(100, p.percentage) : t.status === 'completed' ? 100 : 0
    const isSender = t.sender_id === actorID
    const isRecipient = t.recipient_id === actorID
    const showBar = t.status === 'transferring' || uploadingID === t.id
    const peerID = isSender ? t.recipient_id : t.sender_id
    const when = t.completed_at ?? t.created_at
    const dot = t.file_name.lastIndexOf('.')
    const hasExt = dot > 0 && dot < t.file_name.length - 1
    const stem = hasExt ? t.file_name.slice(0, dot) : t.file_name
    const ext = hasExt ? t.file_name.slice(dot) : ''

    return (
      <div className="py-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="flex min-w-0 flex-1 basis-60 items-start gap-3">
            <span
              aria-hidden="true"
              className={
                isSender
                  ? 'grid size-9 shrink-0 place-items-center border-[3px] border-ink bg-primary'
                  : 'grid size-9 shrink-0 place-items-center border-[3px] border-ink bg-accent text-surface'
              }
            >
              {isSender ? <ArrowUpFromLine className="size-4" /> : <ArrowDownToLine className="size-4" />}
            </span>
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <p className="flex min-w-0 items-baseline font-display font-bold" title={t.file_name}>
                  <span className="truncate">{stem}</span>
                  {ext && <span className="shrink-0">{ext}</span>}
                </p>
                <Badge variant={STATUS_VARIANT[t.status]}>{STATUS_LABEL[t.status]}</Badge>
              </div>
              <p className="mt-1 font-mono text-[11px] text-ink/80">
                {isSender ? 'Sent to' : 'From'} {peerName(peerID)}, {formatBytes(t.file_size)},{' '}
                {formatDateTimeShort(when)}
                {t.failure_reason ? `. ${t.failure_reason}` : ''}
              </p>
              {t.status === 'completed' && t.sha256 && (
                <p className="mt-1 font-mono text-[11px] break-all text-ink/70">sha256 {t.sha256.slice(0, 16)}</p>
              )}
            </div>
          </div>

          <div className="flex w-full flex-nowrap items-stretch gap-2">
            {!history && t.status === 'pending' && isRecipient && (
              <>
                <Button size="sm" className="min-w-0 flex-1 shrink" onClick={() => void accept(t.id)}>
                  <Check aria-hidden="true" /> Accept
                </Button>
                <Confirm
                  trigger={
                    <Button size="sm" variant="outline" className="min-w-0 flex-1 shrink">
                      Reject
                    </Button>
                  }
                  title="Reject this transfer?"
                  description={`"${t.file_name}" will not be sent.`}
                  confirmLabel="Reject"
                  onConfirm={() => void reject(t.id)}
                />
              </>
            )}
            {!history && t.status === 'accepted' && isSender && (
              files[t.id] ? (
                <Button size="sm" className="min-w-0 flex-1 shrink" onClick={() => void uploadNow(t.id)} disabled={uploadingID === t.id}>
                  <Upload aria-hidden="true" /> {uploadingID === t.id ? 'Uploading' : 'Upload file'}
                </Button>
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
                  <Button size="sm" className="min-w-0 flex-1 shrink" onClick={() => repickRefs.current[t.id]?.click()}>
                    <Upload aria-hidden="true" /> Select file to upload
                  </Button>
                </>
              )
            )}
            {t.status === 'completed' && isRecipient && (
              <Button size="sm" asChild className="min-w-0 flex-1 shrink">
                <a href={transferContentURL(t.id)} download={t.file_name}>
                  <Download aria-hidden="true" /> Download
                </a>
              </Button>
            )}
            {t.status === 'failed' && isSender && files[t.id] && (
              <Button size="sm" variant="secondary" className="min-w-0 flex-1 shrink" onClick={() => void sendFile(t.recipient_id, files[t.id])}>
                <RotateCcw aria-hidden="true" /> Retry with same file
              </Button>
            )}
            {!history && (t.status === 'pending' || t.status === 'accepted' || t.status === 'transferring') && (
              <Confirm
                trigger={
                  <Button size="sm" variant="outline" className="min-w-0 flex-1 shrink">
                    <X aria-hidden="true" /> Cancel
                  </Button>
                }
                title="Cancel this transfer?"
                description="Any partial file is deleted. This cannot be undone."
                confirmLabel="Cancel transfer"
                onConfirm={() => void cancel(t.id)}
              />
            )}
          </div>
        </div>

        {showBar && (
          <div className="mt-3">
            <div
              className="gb-progress-track h-4 overflow-hidden border-[3px] border-ink"
              role="progressbar"
              aria-label={`Upload progress for ${t.file_name}`}
              aria-valuenow={Math.round(pct)}
              aria-valuemin={0}
              aria-valuemax={100}
              style={{ '--gb-progress': Math.min(1, Math.max(0, pct / 100)) } as CSSProperties}
            >
              <div className="gb-progress-fill h-full w-full" />
            </div>
            <p className="mt-1 font-mono text-xs font-bold">
              {p ? `${formatBytes(p.bytes)} of ${formatBytes(p.total)}, ` : ''}
              {Math.round(pct)}%
            </p>
          </div>
        )}

        {t.status === 'failed' && !history && (
          <p className="mt-2 font-sans text-sm leading-relaxed text-ink/80">
            The recipient must accept a retry again. If no file is kept here, select it above and send anew.
          </p>
        )}
      </div>
    )
  }

  const section = (title: string, rows: Transfer[]) =>
    rows.length > 0 && (
      <section key={title} className="mt-5 first:mt-0" aria-label={title}>
        <h3 className="border-b-[3px] border-ink pb-1 font-mono text-xs font-bold">{title}</h3>
        <ul className="divide-y-[3px] divide-ink">
          {rows.map((t) => (
            <li key={t.id}>{renderRow(t, false)}</li>
          ))}
        </ul>
      </section>
    )

  const sendCard = (
      <Card className="p-5 sm:p-6" aria-labelledby="send-heading">
        <CardHeader>
          <div>
            <CardTitle id="send-heading">Send a file</CardTitle>
            <CardDescription>Pick a recipient, choose a file, then send a request.</CardDescription>
          </div>
          <span
            aria-hidden="true"
            className="grid size-10 shrink-0 place-items-center border-[3px] border-ink bg-primary shadow-brutal-sm"
          >
            <Send className="size-5" />
          </span>
        </CardHeader>

        <div className="mt-4 flex flex-col gap-3">
          {isHost ? (
            devices.length > 0 ? (
              <div className="min-w-0">
                <label htmlFor="recipient-select" className="mb-1 block font-sans text-sm font-bold">
                  Recipient
                </label>
                <Select value={effectiveRecipientID} onValueChange={setRecipientID}>
                  <SelectTrigger id="recipient-select" aria-label="Recipient">
                    <SelectValue placeholder="Choose a device" />
                  </SelectTrigger>
                  <SelectContent>
                    {devices.map((d) => (
                      <SelectItem key={d.id} value={d.id}>
                        {d.name} ({d.platform})
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            ) : (
              <p className="font-sans text-sm text-ink/80">No paired devices</p>
            )
          ) : (
            <p className="font-sans text-sm font-bold">
              To: <span className="font-display">Windows host</span>
            </p>
          )}

          <div className="min-w-0">
            <div className="mb-1 flex items-center justify-between gap-2">
              <label htmlFor="send-file" className="font-sans text-sm font-bold">
                Files
              </label>
              {selectedFiles.length > 0 && (
                <Button size="sm" variant="outline" aria-label="Clear selected files" onClick={clearSelectedFiles}>
                  <X aria-hidden="true" /> Clear
                </Button>
              )}
            </div>
            <Input
              ref={fileInputRef}
              id="send-file"
              type="file"
              multiple
              aria-label="Files to send"
              onChange={(e) => setSelectedFiles(e.target.files ? Array.from(e.target.files) : [])}
              className="h-auto cursor-pointer py-2 text-sm file:mr-3 file:cursor-pointer file:border-[3px] file:border-ink file:bg-accent file:px-3 file:py-1.5 file:font-mono file:text-xs file:font-bold file:text-surface file:shadow-brutal-sm"
            />
            {selectedFiles.length > 0 && (
              <ul className="mt-2 flex flex-col gap-1">
                {selectedFiles.map((f, i) => (
                  <li key={`${f.name}-${f.size}-${i}`} className="flex items-center justify-between gap-2 font-mono text-[11px] text-ink/80">
                    <span className="min-w-0 truncate">
                      {f.name} ({formatBytes(f.size)})
                    </span>
                    <Button
                      size="sm"
                      variant="outline"
                      aria-label={`Remove ${f.name}`}
                      onClick={() => {
                        const next = selectedFiles.filter((_, j) => j !== i)
                        setSelectedFiles(next)
                        if (next.length === 0 && fileInputRef.current) fileInputRef.current.value = ''
                      }}
                    >
                      <X aria-hidden="true" />
                    </Button>
                  </li>
                ))}
              </ul>
            )}
          </div>

          <Button
            className="self-start"
            disabled={selectedFiles.length === 0 || (isHost && !effectiveRecipientID) || (!isHost && !actorID)}
            onClick={() => {
              if (selectedFiles.length === 0) return
              const target = isHost ? effectiveRecipientID : 'host'
              const filesToSend = selectedFiles
              clearSelectedFiles()
              void (async () => {
                for (const f of filesToSend) {
                  await sendFile(target, f)
                }
              })()
            }}
          >
            <Send aria-hidden="true" /> Send request{selectedFiles.length > 1 ? ` (${selectedFiles.length})` : ''}
          </Button>
        </div>

        {error && (
          <Alert variant="destructive" className="mt-4">
            <CircleAlert aria-hidden="true" />
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
      </Card>
  )

  const listCard = (
    <>
      <Card className="p-5 sm:p-6" aria-labelledby="transfers-heading">
        <CardTitle id="transfers-heading">Transfers</CardTitle>
        <Tabs value={tab} onValueChange={setTab} className="mt-4">
          <TabsList>
            <TabsTrigger value="active">
              Active{' '}
              <Badge variant="outline" className="px-1.5 py-0">
                {activeCount}
              </Badge>
            </TabsTrigger>
            <TabsTrigger value="history">
              History{' '}
              <Badge variant="outline" className="px-1.5 py-0">
                {finished.length}
              </Badge>
            </TabsTrigger>
          </TabsList>

          <TabsContent value="active" className="pt-4">
            {incoming.length > 1 && (
              <Button
                className="mb-4"
                onClick={() => {
                  void (async () => {
                    for (const t of incoming) {
                      await accept(t.id)
                    }
                  })()
                }}
              >
                <Check aria-hidden="true" /> Accept all ({incoming.length})
              </Button>
            )}
            {activeCount === 0 && (
              <p className="border-[3px] border-ink bg-paper px-4 py-3 font-sans text-sm font-medium">
                No active transfers. Send a file above to get started.
              </p>
            )}
            {section('Incoming requests', incoming)}
            {section('Accepted, upload pending', outgoingAccepted)}
            {section('Active transfers', active)}
          </TabsContent>

          <TabsContent value="history" className="pt-4">
            {finished.length === 0 ? (
              <p className="border-[3px] border-ink bg-paper px-4 py-3 font-sans text-sm font-medium">
                No finished transfers yet.
              </p>
            ) : (
              <>
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <p className="font-sans text-sm text-ink/80">
                    History is read-only. Completed files stay available for download.
                  </p>
                  <Confirm
                    trigger={
                      <Button size="sm" variant="outline">
                        <Trash2 aria-hidden="true" /> Clear history
                      </Button>
                    }
                    title="Clear transfer history?"
                    description="Finished transfers and their stored files are permanently deleted. Active transfers are kept. This cannot be undone."
                    confirmLabel="Clear history"
                    onConfirm={() => void clearHistory()}
                  />
                </div>
                <ul className="mt-2 divide-y-[3px] divide-ink">
                  {finished.map((t) => (
                    <li key={t.id}>{renderRow(t, true)}</li>
                  ))}
                </ul>
              </>
            )}
          </TabsContent>
        </Tabs>
      </Card>

      {transfers.length === 0 && (
        <p className="mt-4 text-center font-sans text-sm text-ink/70">No transfers yet.</p>
      )}
    </>
  )

  if (children) {
    return <>{children({ sendCard, listCard })}</>
  }
  return (
    <div className="flex min-w-0 flex-col gap-6">
      {sendCard}
      {listCard}
    </div>
  )
}
