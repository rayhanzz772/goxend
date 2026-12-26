import { Unplug } from 'lucide-react'
import { useEffect } from 'react'

import { Button } from '../components/ui/button'
import { Card } from '../components/ui/card'
import { useDevicesStore } from '../store/devices'
import ConnectionPill from './ConnectionPill'
import Confirm from './Confirm'
import TransferPanel from './TransferPanel'

export default function DeviceHome() {
  const { me, revoked, revoke, connectEvents, disconnectEvents } = useDevicesStore()

  useEffect(() => {
    connectEvents()
    return () => disconnectEvents()
  }, [connectEvents, disconnectEvents])

  if (revoked || !me) {
    return (
      <main className="grid min-h-[calc(100vh-36px)] place-items-center px-4 py-8">
        <Card className="w-full max-w-sm p-6 text-center">
          <span
            aria-hidden="true"
            className="mx-auto grid size-12 place-items-center border-[3px] border-ink bg-primary shadow-brutal-sm"
          >
            <Unplug className="size-5" />
          </span>
          <h1 className="mt-4 text-2xl font-black">Pairing revoked</h1>
          <p className="mt-2 text-sm leading-relaxed text-ink/80">
            The host removed this device. Scan a new QR code on the host to pair again.
          </p>
        </Card>
      </main>
    )
  }

  return (
    <main className="mx-auto flex min-h-[calc(100vh-36px)] w-full max-w-3xl flex-col items-center px-4 py-8 sm:px-6">
      <header className="flex w-full flex-col items-center gap-3 border-[3px] border-ink bg-surface p-6 text-center shadow-brutal">
        <div
          aria-hidden="true"
          className="hazard-stripes -mx-6 -mt-6 mb-3 h-3 border-b-[3px] border-ink"
        />
        <span
          aria-hidden="true"
          className="grid size-12 place-items-center border-[3px] border-ink gb-mark font-display text-lg font-black shadow-brutal-sm"
        >
          GB
        </span>
        <h1 className="text-3xl leading-[0.95] font-black [overflow-wrap:break-word]">
          Connected as {me.name}
        </h1>
        <p className="font-sans text-sm text-ink/80">
          {me.platform}, {me.device_type}
        </p>
        <ConnectionPill className="items-center" />
        <Confirm
          trigger={
            <Button variant="outline" className="mt-1">
              Disconnect this device
            </Button>
          }
          title="Disconnect this device?"
          description="The host removes this pairing. You will need to scan a new QR code to reconnect."
          confirmLabel="Disconnect"
          onConfirm={() => {
            void revoke(me.id).then(() => window.location.reload())
          }}
        />
      </header>
      <div className="mt-6 w-full">
        <TransferPanel isHost={false} />
      </div>
    </main>
  )
}
