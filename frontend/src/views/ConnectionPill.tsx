import { useEffect, useState } from 'react'

import { useDevicesStore } from '../store/devices'

export default function ConnectionPill() {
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

  const styles = {
    online: 'bg-emerald-950/60 text-emerald-300',
    connecting: 'bg-amber-950/60 text-amber-300',
    offline: 'bg-red-950/60 text-red-300',
  }[connection]
  const label = connection === 'online' ? 'Live' : connection === 'connecting' ? 'Reconnecting…' : 'Offline'

  return (
    <>
      <span className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium ${styles}`}>
        <span className="h-2 w-2 rounded-full bg-current" />
        {label}
      </span>
      {!browserOnline && (
        <p className="text-sm text-red-300">No network connection — reconnecting automatically when it returns.</p>
      )}
    </>
  )
}
