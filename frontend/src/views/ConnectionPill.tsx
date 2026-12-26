import { useEffect, useState } from 'react'

import { Badge } from '../components/ui/badge'
import { cn } from '../lib/utils'
import { useDevicesStore } from '../store/devices'

export default function ConnectionPill({ className }: { className?: string }) {
  const connection = useDevicesStore((s) => s.connection)
  const [browserOnline, setBrowserOnline] = useState(navigator.onLine)

  useEffect(() => {
    const on = () => setBrowserOnline(true)
    const off = () => setBrowserOnline(false)
    window.addEventListener('online', on)
    window.addEventListener('offline', off)
    return () => {
      window.removeEventListener('online', on)
      window.removeEventListener('offline', off)
    }
  }, [])

  const variant = connection === 'online' ? 'blue' : connection === 'connecting' ? 'orange' : 'ink'
  const label = connection === 'online' ? 'Live' : connection === 'connecting' ? 'Reconnecting' : 'Offline'

  return (
    <div className={cn('flex flex-col gap-1', className ?? 'items-end')}>
      <Badge variant={variant} role="status" aria-live="polite">
        {label}
      </Badge>
      {!browserOnline && (
        <p className="font-sans text-sm font-medium text-ink" role="status">
          No network. Reconnecting automatically when it returns.
        </p>
      )}
    </div>
  )
}
