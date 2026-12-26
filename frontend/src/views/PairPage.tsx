import { CircleAlert, CircleCheck } from 'lucide-react'
import { useMemo, useState } from 'react'

import { Alert, AlertDescription } from '../components/ui/alert'
import { Button } from '../components/ui/button'
import { Card, CardDescription } from '../components/ui/card'
import { Input } from '../components/ui/input'
import { ApiError, joinPairing } from '../lib/api'

type Phase = 'idle' | 'submitting' | 'success' | 'error'

const ERROR_MESSAGES: Record<string, string> = {
  PAIRING_EXPIRED: 'This pairing code has expired. Ask the host for a new QR code, then scan it again.',
  PAIRING_USED: 'This pairing code has already been used. Ask the host for a new QR code.',
  PAIRING_INVALID: 'This pairing code is invalid. Scan the QR code shown on the host again.',
  NETWORK_ERROR: 'Could not reach the host. Make sure this phone is on the same WiFi network.',
}

function guessPlatform(): { platform: string; deviceType: string; defaultName: string } {
  const ua = navigator.userAgent
  if (/Android/i.test(ua)) return { platform: 'android', deviceType: 'phone', defaultName: 'My Android phone' }
  if (/iPhone|iPad/i.test(ua)) return { platform: 'ios', deviceType: 'phone', defaultName: 'My iPhone' }
  if (/Windows/i.test(ua)) return { platform: 'windows', deviceType: 'desktop', defaultName: 'This PC' }
  if (/Macintosh/i.test(ua)) return { platform: 'macos', deviceType: 'desktop', defaultName: 'This Mac' }
  return { platform: 'web', deviceType: 'unknown', defaultName: 'This device' }
}

export default function PairPage() {
  const params = useMemo(() => new URLSearchParams(window.location.search), [])
  const token = params.get('token') ?? ''
  const fingerprint = params.get('fp') ?? ''
  const guess = useMemo(() => guessPlatform(), [])
  const [name, setName] = useState(guess.defaultName)
  const [phase, setPhase] = useState<Phase>('idle')
  const [message, setMessage] = useState<string | null>(null)

  const submit = async () => {
    if (!token) {
      setPhase('error')
      setMessage(ERROR_MESSAGES.PAIRING_INVALID)
      return
    }
    setPhase('submitting')
    setMessage(null)
    try {
      await joinPairing(token, name, guess.platform, guess.deviceType)
      setPhase('success')
      setTimeout(() => {
        window.location.href = '/'
      }, 900)
    } catch (e) {
      setPhase('error')
      setMessage(
        e instanceof ApiError
          ? (ERROR_MESSAGES[e.code] ?? e.message)
          : 'Pairing failed. Please try again.',
      )
    }
  }

  return (
    <main className="relative grid min-h-[calc(100vh-36px)] place-items-center overflow-x-clip px-4 py-10">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute top-10 left-[8%] hidden size-24 rotate-12 border-[3px] border-ink bg-primary shadow-brutal lg:block"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute right-[10%] bottom-12 hidden size-32 border-[3px] border-ink bg-accent shadow-brutal lg:block"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute top-1/3 right-[22%] hidden size-10 -rotate-12 border-[3px] border-ink bg-ink shadow-brutal-sm xl:block"
      />

      <Card className="relative w-full max-w-md p-6 sm:p-8">
        <h1 className="font-display text-3xl leading-[0.95] font-black">Pair this device</h1>
        <CardDescription className="mt-2">
          Connect to the GoBridge host on this network.
        </CardDescription>

        <form
          className="mt-5"
          onSubmit={(e) => {
            e.preventDefault()
            void submit()
          }}
        >
          <label htmlFor="device-name" className="mb-1 block font-sans text-sm font-bold">
            Device name
          </label>

          {fingerprint && (
            <Alert className="mb-4">
              <CircleAlert aria-hidden="true" />
              <AlertDescription>
                Host certificate fingerprint: <span className="font-mono break-all">{fingerprint}</span> — check it
                matches the host screen before pairing.
              </AlertDescription>
            </Alert>
          )}
          <Input
            id="device-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={64}
            disabled={phase === 'submitting' || phase === 'success'}
          />

          {phase === 'error' && message && (
            <Alert variant="destructive" className="mt-4">
              <CircleAlert aria-hidden="true" />
              <AlertDescription>{message}</AlertDescription>
            </Alert>
          )}
          {phase === 'success' && (
            <Alert variant="success" className="mt-4">
              <CircleCheck aria-hidden="true" />
              <AlertDescription>Paired successfully. Redirecting.</AlertDescription>
            </Alert>
          )}
          {!token && (
            <Alert variant="default" className="mt-4">
              <CircleAlert aria-hidden="true" />
              <AlertDescription>No pairing code found in this link. Scan the host QR code.</AlertDescription>
            </Alert>
          )}

          <Button
            type="submit"
            size="lg"
            className="mt-5 w-full"
            disabled={phase === 'submitting' || phase === 'success' || !token}
          >
            {phase === 'submitting' ? 'Pairing' : 'Pair device'}
          </Button>
        </form>
      </Card>
    </main>
  )
}
