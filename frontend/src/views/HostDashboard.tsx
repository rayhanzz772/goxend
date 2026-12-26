import { QRCodeSVG } from 'qrcode.react'
import { useEffect, useState } from 'react'

import { useDevicesStore } from '../store/devices'
import { useHealthStore } from '../store/health'
import ConnectionPill from './ConnectionPill'
import TransferPanel from './TransferPanel'

function formatLastSeen(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

export default function HostDashboard() {
  const { devices, pairing, loading, error, fetchDevices, createPairing, revoke, connectEvents, disconnectEvents } =
    useDevicesStore()
  const { status: healthStatus, fetchHealth } = useHealthStore()
  const [confirmID, setConfirmID] = useState<string | null>(null)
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
    <main className="mx-auto min-h-screen w-full max-w-3xl p-4 text-neutral-100 sm:p-8">
      <header className="flex flex-wrap items-baseline justify-between gap-2">
        <h1 className="text-2xl font-semibold tracking-tight">GoBridge Host</h1>
        <p className="text-sm text-neutral-400">
          {window.location.host} · server{' '}
          <span className={healthStatus === 'healthy' ? 'text-emerald-400' : 'text-amber-400'}>
            {healthStatus ?? '…'}
          </span>
        </p>
        <ConnectionPill />
      </header>

      {error && <p className="mt-4 rounded-lg bg-red-950/60 px-4 py-2 text-sm text-red-300">{error}</p>}

      <section className="mt-6 flex flex-col items-center gap-4 rounded-2xl border border-neutral-800 bg-neutral-900 p-6 sm:flex-row sm:gap-8">
        <div className="rounded-xl bg-white p-3">
          {pairing ? (
            <QRCodeSVG value={pairing.pairing_url} size={200} />
          ) : (
            <div className="flex h-[200px] w-[200px] items-center justify-center text-sm text-neutral-500">
              {loading ? 'Generating…' : 'No QR code'}
            </div>
          )}
        </div>
        <div className="text-center sm:text-left">
          <h2 className="text-lg font-medium">Pair a device</h2>
          <p className="mt-1 text-sm text-neutral-400">
            Scan with your phone camera to open GoBridge. Code expires in{' '}
            <span className="font-mono text-neutral-200">{countdown}</span>.
          </p>
          {pairing && pairing.pairing_urls && pairing.pairing_urls.length > 1 && (
            <p className="mt-2 text-xs text-neutral-500">
              QR uses {(() => { try { return new URL(pairing.pairing_url).host } catch { return pairing.pairing_url } })()}.
              If the phone can't reach it (e.g. phone hotspot), set{' '}
              <code className="text-neutral-300">GOBRIDGE_ADVERTISE_HOST</code> to this PC's Wi-Fi address on that
              network and restart. Other addresses on this PC:{' '}
              {pairing.pairing_urls.map((u) => { try { return new URL(u).host } catch { return u } }).join(', ')}
            </p>
          )}
          <button
            onClick={() => void createPairing()}
            className="mt-4 rounded-lg bg-white px-4 py-2 text-sm font-medium text-neutral-900 transition hover:bg-neutral-200"
          >
            Generate new QR code
          </button>
        </div>
      </section>

      <section className="mt-6 rounded-2xl border border-neutral-800 bg-neutral-900 p-6">
        <h2 className="text-lg font-medium">Paired devices</h2>
        {devices.length === 0 ? (
          <p className="mt-3 text-sm text-neutral-400">No devices paired yet.</p>
        ) : (
          <ul className="mt-4 divide-y divide-neutral-800">
            {devices.map((d) => (
              <li key={d.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                <div className="flex items-center gap-3">
                  <span
                    className={`inline-block h-2.5 w-2.5 rounded-full ${d.connected ? 'bg-emerald-400' : 'bg-neutral-600'}`}
                    title={d.connected ? 'online' : 'offline'}
                  />
                  <div>
                    <p className="font-medium">
                      {d.name}{' '}
                      <span className="text-sm font-normal text-neutral-400">
                        · {d.platform} · {d.device_type}
                      </span>
                    </p>
                    <p className="text-xs text-neutral-500">
                      {d.connected ? 'online' : `last seen ${formatLastSeen(d.last_seen_at)}`}
                    </p>
                  </div>
                </div>
                {confirmID === d.id ? (
                  <span className="flex items-center gap-2 text-sm">
                    <span className="text-red-300">Revoke?</span>
                    <button
                      onClick={() => {
                        void revoke(d.id)
                        setConfirmID(null)
                      }}
                      className="rounded-md bg-red-500 px-3 py-1 font-medium text-white hover:bg-red-400"
                    >
                      Yes
                    </button>
                    <button
                      onClick={() => setConfirmID(null)}
                      className="rounded-md bg-neutral-700 px-3 py-1 hover:bg-neutral-600"
                    >
                      No
                    </button>
                  </span>
                ) : (
                  <button
                    onClick={() => setConfirmID(d.id)}
                    className="rounded-md bg-neutral-800 px-3 py-1 text-sm text-red-300 hover:bg-neutral-700"
                  >
                    Revoke
                  </button>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>

      <TransferPanel isHost />
    </main>
  )
}
