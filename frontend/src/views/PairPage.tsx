import { useMemo, useState } from 'react'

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
  const token = useMemo(() => new URLSearchParams(window.location.search).get('token') ?? '', [])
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
    <main className="flex min-h-screen items-center justify-center bg-neutral-950 p-4 text-neutral-100">
      <section className="w-full max-w-sm rounded-2xl border border-neutral-800 bg-neutral-900 p-6">
        <h1 className="text-xl font-semibold">Pair this device</h1>
        <p className="mt-1 text-sm text-neutral-400">
          Connect to the GoBridge host on this network as:
        </p>
        <label className="mt-4 block text-sm text-neutral-300" htmlFor="device-name">
          Device name
        </label>
        <input
          id="device-name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={64}
          disabled={phase === 'submitting' || phase === 'success'}
          className="mt-1 w-full rounded-lg border border-neutral-700 bg-neutral-950 px-3 py-2 text-neutral-100 outline-none focus:border-neutral-400 disabled:opacity-50"
        />

        {phase === 'error' && message && (
          <p className="mt-4 rounded-lg bg-red-950/60 px-3 py-2 text-sm text-red-300" role="alert">
            {message}
          </p>
        )}
        {phase === 'success' && (
          <p className="mt-4 rounded-lg bg-emerald-950/60 px-3 py-2 text-sm text-emerald-300">
            Paired successfully. Redirecting…
          </p>
        )}

        <button
          onClick={() => void submit()}
          disabled={phase === 'submitting' || phase === 'success' || !token}
          className="mt-5 w-full rounded-lg bg-white px-4 py-2.5 font-medium text-neutral-900 transition hover:bg-neutral-200 disabled:opacity-50"
        >
          {phase === 'submitting' ? 'Pairing…' : 'Pair device'}
        </button>
        {!token && (
          <p className="mt-3 text-sm text-red-300">No pairing code found in this link. Scan the host QR code.</p>
        )}
      </section>
    </main>
  )
}
