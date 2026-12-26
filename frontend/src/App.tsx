import { LoaderCircle } from 'lucide-react'
import { useEffect, useState } from 'react'

import SafetyMarquee from './components/ui/safety-marquee'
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
      <main className="grid min-h-[calc(100vh-36px)] place-items-center px-4">
        <div className="flex flex-col items-center gap-4" role="status">
          <span
            aria-hidden="true"
            className="grid size-14 place-items-center border-[3px] border-ink gb-mark font-display text-xl font-black shadow-brutal"
          >
            GB
          </span>
          <p className="flex items-center gap-2 font-sans text-sm font-bold text-ink">
            <LoaderCircle aria-hidden className="size-4 motion-safe:animate-spin" />
            Connecting to GoBridge
          </p>
        </div>
      </main>
    )
  }
  return isDevice ? <DeviceHome /> : <HostDashboard />
}

export default function App() {
  return (
    <>
      <SafetyMarquee />
      {window.location.pathname.startsWith('/pair') ? <PairPage /> : <Gate />}
    </>
  )
}
