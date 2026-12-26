import { useEffect, useState } from 'react'

import { useDevicesStore } from './store/devices'
import DeviceHome from './views/DeviceHome'
import HostDashboard from './views/HostDashboard'
import PairPage from './views/PairPage'

function Gate() {
  const fetchMe = useDevicesStore((s) => s.fetchMe)
  const [probeDone, setProbeDone] = useState(false)
  const [isDevice, setIsDevice] = useState(false)

  useEffect(() => {
    let alive = true
    void fetchMe().then((ok) => {
      if (!alive) return
      setIsDevice(ok)
      setProbeDone(true)
    })
    return () => {
      alive = false
    }
  }, [fetchMe])

  if (!probeDone) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-neutral-950 text-neutral-400">
        <p>Connecting to GoBridge…</p>
      </main>
    )
  }
  return isDevice ? <DeviceHome /> : <HostDashboard />
}

export default function App() {
  if (window.location.pathname.startsWith('/pair')) {
    return <PairPage />
  }
  return <Gate />
}
