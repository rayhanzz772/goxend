import { LoaderCircle } from 'lucide-react'
import { useEffect, useState } from 'react'

import SafetyMarquee from './components/ui/safety-marquee'
import { getHostStatus } from './lib/api'
import { useDevicesStore } from './store/devices'
import DeviceHome from './views/DeviceHome'
import HostDashboard from './views/HostDashboard'
import HostPinPage from './views/HostPinPage'
import PairPage from './views/PairPage'

type GateView = 'loading' | 'device' | 'pin' | 'dashboard'

function Gate() {
  const fetchMe = useDevicesStore((s) => s.fetchMe)
  const [view, setView] = useState<GateView>('loading')
  const [pinSet, setPinSet] = useState(true)

  useEffect(() => {
    let alive = true
    void (async () => {
      const isDevice = await fetchMe()
      if (!alive) return
      if (isDevice) {
        setView('device')
        return
      }
      try {
        const status = await getHostStatus()
        if (!alive) return
        setPinSet(status.pin_set)
        setView(status.pin_set && status.authenticated ? 'dashboard' : 'pin')
      } catch {
        if (!alive) return
        setPinSet(true)
        setView('pin')
      }
    })()
    return () => {
      alive = false
    }
  }, [fetchMe])

  if (view === 'loading') {
    return (
      <main className="grid min-h-[calc(100vh-36px)] place-items-center px-4">
        <div className="flex flex-col items-center gap-4" role="status">
          <span
            aria-hidden="true"
            className="grid size-14 place-items-center border-[3px] border-ink gb-mark font-display text-xl font-black shadow-brutal"
          >
            GX
          </span>
          <p className="flex items-center gap-2 font-sans text-sm font-bold text-ink">
            <LoaderCircle aria-hidden className="size-4 motion-safe:animate-spin" />
            Connecting to GoXend
          </p>
        </div>
      </main>
    )
  }
  if (view === 'device') return <DeviceHome />
  if (view === 'pin') return <HostPinPage pinSet={pinSet} onSuccess={() => setView('dashboard')} />
  return <HostDashboard />
}

export default function App() {
  return (
    <>
      <SafetyMarquee />
      {window.location.pathname.startsWith('/pair') ? <PairPage /> : <Gate />}
    </>
  )
}
