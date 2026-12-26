import { CircleAlert, ChevronDown, Fingerprint, LogOut, RefreshCw, Smartphone } from 'lucide-react'
import { QRCodeSVG } from 'qrcode.react'
import { useEffect, useState } from 'react'

import { Alert, AlertDescription } from '../components/ui/alert'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card, CardDescription, CardHeader, CardTitle } from '../components/ui/card'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '../components/ui/tooltip'
import { cn } from '../lib/utils'
import { logoutHost } from '../lib/api'
import { formatDateTime } from '../lib/format'
import { useDevicesStore } from '../store/devices'
import { useHealthStore } from '../store/health'
import ConnectionPill from './ConnectionPill'
import Confirm from './Confirm'
import TransferPanel from './TransferPanel'

export default function HostDashboard() {
  const { devices, pairing, loading, error, fetchDevices, createPairing, revoke, connectEvents, disconnectEvents } =
    useDevicesStore()
  const { status: healthStatus, fetchHealth } = useHealthStore()
  const [secondsLeft, setSecondsLeft] = useState<number | null>(null)

  useEffect(() => {
    void fetchDevices()
    void fetchHealth()
    void createPairing()
    connectEvents()
    return () => disconnectEvents()
  }, [fetchDevices, fetchHealth, createPairing, connectEvents, disconnectEvents])

  useEffect(() => {
    if (!pairing) return
    const update = () => {
      const left = Math.max(0, Math.floor((new Date(pairing.expires_at).getTime() - Date.now()) / 1000))
      setSecondsLeft(left)
      if (left <= 0) void createPairing()
    }
    update()
    const id = setInterval(update, 1000)
    return () => clearInterval(id)
  }, [pairing, createPairing])

  const countdown =
    secondsLeft === null ? '--:--' : `${Math.floor(secondsLeft / 60)}:${String(secondsLeft % 60).padStart(2, '0')}`

  return (
    <main className="mx-auto w-full max-w-6xl px-4 pt-8 pb-16 sm:px-6 lg:px-8">
      <header className="flex flex-wrap items-center justify-between gap-4 border-b-[3px] border-ink pb-6">
        <div className="flex min-w-0 items-center gap-3">
          <span
            aria-hidden="true"
            className="grid size-12 shrink-0 place-items-center border-[3px] border-ink gb-mark font-display text-lg font-black shadow-brutal-sm"
          >
            GX
          </span>
          <div className="min-w-0">
            <p className="mt-2 font-sans text-sm font-medium text-ink/80">
              {window.location.host} // server:{' '}
              <span
                className={cn(
                  'inline-flex items-center border-[3px] border-ink px-1.5 py-0.5',
                  healthStatus === 'healthy' ? 'bg-accent text-surface' : 'bg-primary text-ink',
                )}
              >
                {healthStatus ?? 'connecting'}
              </span>
            </p>
          </div>
        </div>
        <nav aria-label="System status" className="flex items-center gap-3">
          <ConnectionPill />
          <Button
            size="sm"
            variant="outline"
            aria-label="Lock host"
            title="Lock host"
            onClick={() => {
              void logoutHost().then(() => window.location.reload())
            }}
          >
            <LogOut aria-hidden="true" /> Lock
          </Button>
        </nav>
      </header>

      {error && (
        <Alert variant="destructive" className="mt-6">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      <div className="mt-8 grid gap-6 lg:grid-cols-[minmax(0,380px)_minmax(0,1fr)]">
        <div className="flex flex-col gap-6">
          <Card className="p-5 sm:p-6" aria-labelledby="pair-heading">
            <div
              aria-hidden="true"
              className="hazard-stripes -mx-5 -mt-5 mb-5 h-3 border-b-[3px] border-ink sm:-mx-6 sm:-mt-6"
            />
            <CardHeader className="flex-wrap">
              <div>
                <CardTitle id="pair-heading">Pair a device</CardTitle>
                <CardDescription>Scan with your phone camera.</CardDescription>
              </div>
              <Button size="icon" onClick={() => void createPairing()} aria-label="Generate new QR code" title="Generate new QR code">
                <RefreshCw aria-hidden="true" />
              </Button>
            </CardHeader>

            <div className="mt-5 flex flex-col items-center gap-4">
              <div className="gb-qr-ground border-[3px] border-ink p-3 shadow-brutal">
                {pairing ? (
                  <QRCodeSVG value={pairing.pairing_url} size={168} />
                ) : (
                  <div className="grid size-[168px] place-items-center font-sans text-sm text-ink/70">
                    {loading ? 'Generating QR' : 'No QR code'}
                  </div>
                )}
              </div>

              <div className="flex flex-wrap items-center justify-center gap-3">
                <p className="font-sans text-sm font-bold">
                  Code expires in{' '}
                  <Badge variant="blue" className="ml-1 align-middle tabular-nums">
                    {countdown}
                  </Badge>
                </p>
                {pairing?.certificate_fingerprint && (
                  <TooltipProvider>
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <Button size="icon" variant="outline" aria-label="Show certificate fingerprint">
                          <Fingerprint aria-hidden="true" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent sideOffset={6}>
                        <p className="font-sans text-sm font-bold">Certificate fingerprint</p>
                        <p className="mt-1 font-mono text-[11px] break-all text-ink/80">
                          {pairing.certificate_fingerprint}
                        </p>
                        <p className="mt-1 font-sans text-xs text-ink/70">
                          On the phone, compare this with the certificate warning before continuing.
                        </p>
                      </TooltipContent>
                    </Tooltip>
                  </TooltipProvider>
                )}
              </div>

              {pairing && pairing.pairing_urls && pairing.pairing_urls.length > 1 && (
                <details className="group w-full border-[3px] border-ink bg-paper px-3 py-2 text-sm shadow-brutal-sm">
                  <summary className="flex cursor-pointer list-none items-center justify-between gap-2 font-sans text-sm font-bold [&::-webkit-details-marker]:hidden">
                    Phone cannot reach this address?
                    <ChevronDown
                      aria-hidden="true"
                      className="size-4 shrink-0 text-ink transition-transform duration-100 group-open:rotate-180"
                    />
                  </summary>
                  <p className="mt-2 text-sm leading-relaxed text-ink/85">
                    QR uses{' '}
                    {
                      (() => {
                        try {
                          return new URL(pairing.pairing_url).host
                        } catch {
                          return pairing.pairing_url
                        }
                      })()
                    }
                    . If the phone cannot reach it (for example on a phone hotspot), set{' '}
                    <code className="bg-accent px-1 py-0.5 font-mono text-xs text-surface">
                      GOXEND_ADVERTISE_HOST
                    </code>{' '}
                    to this PC Wi-Fi address on that network and restart. Other addresses on this PC:{' '}
                    {pairing.pairing_urls
                      .map((u) => {
                        try {
                          return new URL(u).host
                        } catch {
                          return u
                        }
                      })
                      .join(', ')}
                  </p>
                </details>
              )}
            </div>
          </Card>

          <Card className="p-5 sm:p-6" aria-labelledby="devices-heading">
            <CardHeader>
              <CardTitle id="devices-heading">Paired devices</CardTitle>
              <Badge variant="paper">{devices.length}</Badge>
            </CardHeader>

            {devices.length === 0 ? (
              <p className="mt-3 font-sans text-sm text-ink/80">
                No devices paired yet. Scan the QR code with a phone camera.
              </p>
            ) : (
              <ul className="mt-3 divide-y-[3px] divide-ink">
                {devices.map((d) => (
                  <li key={d.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                    <div className="flex min-w-0 items-center gap-3">
                      <span
                        aria-hidden="true"
                        className="grid size-10 shrink-0 place-items-center border-[3px] border-ink bg-accent text-surface"
                      >
                        <Smartphone className="size-5" />
                      </span>
                      <div className="min-w-0">
                        <p className="font-display font-black [overflow-wrap:anywhere]">{d.name}</p>
                        <p className="font-mono text-[11px] text-ink/80">
                          {d.platform}, {d.device_type}.{' '}
                          {d.connected ? 'Online now' : `Last seen ${formatDateTime(d.last_seen_at)}`}
                        </p>
                      </div>
                    </div>
                    <div className="flex items-center gap-2">
                      <Badge variant={d.connected ? 'blue' : 'muted'}>
                        {d.connected ? 'Online' : 'Offline'}
                      </Badge>
                      <Confirm
                        trigger={
                          <Button size="sm" variant="outline">
                            Revoke
                          </Button>
                        }
                        title={`Revoke ${d.name}?`}
                        description="This device loses access immediately and must pair again."
                        confirmLabel="Revoke device"
                        onConfirm={() => void revoke(d.id)}
                      />
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>

        <TransferPanel isHost />
      </div>
    </main>
  )
}
