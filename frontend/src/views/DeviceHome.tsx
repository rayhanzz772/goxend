import { useEffect } from 'react'

import { useDevicesStore } from '../store/devices'
import ConnectionPill from './ConnectionPill'
import TransferPanel from './TransferPanel'

export default function DeviceHome() {
  const { me, revoked, revoke, connectEvents, disconnectEvents } = useDevicesStore()

  useEffect(() => {
    connectEvents()
    return () => disconnectEvents()
  }, [connectEvents, disconnectEvents])

  if (revoked || !me) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-neutral-950 p-4 text-neutral-100">
        <section className="w-full max-w-sm rounded-2xl border border-neutral-800 bg-neutral-900 p-6 text-center">
          <h1 className="text-xl font-semibold">Pairing revoked</h1>
          <p className="mt-2 text-sm text-neutral-400">
            The host removed this device. Scan a new QR code on the host to pair again.
          </p>
        </section>
      </main>
    )
  }

  return (
    <main className="flex min-h-screen flex-col items-center bg-neutral-950 p-4 text-neutral-100">
      <section className="mt-8 w-full max-w-sm rounded-2xl border border-neutral-800 bg-neutral-900 p-6 text-center">
        <h1 className="text-xl font-semibold">Connected as {me.name}</h1>
        <p className="mt-2 text-sm text-neutral-400">
          {me.platform} · {me.device_type}
        </p>
        <div className="mt-3 flex justify-center">
          <ConnectionPill />
        </div>
        <p className="mt-4 text-sm text-neutral-500">File transfer arrives in the next phase.</p>
        <button
          onClick={() => void revoke(me.id).then(() => window.location.reload())}
          className="mt-5 rounded-lg bg-neutral-800 px-4 py-2 text-sm text-red-300 hover:bg-neutral-700"
        >
          Disconnect this device
        </button>
      </section>
      <div className="w-full max-w-3xl">
        <TransferPanel isHost={false} />
      </div>
    </main>
  )
}
