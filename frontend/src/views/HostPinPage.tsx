import { CircleAlert, KeyRound } from 'lucide-react'
import { useState } from 'react'

import { Alert, AlertDescription } from '../components/ui/alert'
import { Button } from '../components/ui/button'
import { Card, CardDescription, CardTitle } from '../components/ui/card'
import { Input } from '../components/ui/input'
import { ApiError, authHostPIN, setupHostPIN } from '../lib/api'

export default function HostPinPage({ pinSet, onSuccess }: { pinSet: boolean; onSuccess: () => void }) {
  const [pin, setPin] = useState('')
  const [confirm, setConfirm] = useState('')
  const [phase, setPhase] = useState<'idle' | 'submitting' | 'error'>('idle')
  const [message, setMessage] = useState<string | null>(null)

  const submit = async () => {
    if (!pinSet && pin !== confirm) {
      setPhase('error')
      setMessage('PINs do not match. Enter the same PIN twice.')
      return
    }
    setPhase('submitting')
    setMessage(null)
    try {
      if (pinSet) {
        await authHostPIN(pin)
      } else {
        await setupHostPIN(pin)
      }
      onSuccess()
    } catch (e) {
      setPhase('error')
      setMessage(
        e instanceof ApiError
          ? e.code === 'INVALID_PIN'
            ? 'Incorrect PIN. Try again.'
            : e.code === 'RATE_LIMITED'
              ? 'Too many attempts. Wait a minute and try again.'
              : (e.message ?? 'PIN failed. Please try again.')
          : 'PIN failed. Please try again.',
      )
    }
  }

  return (
    <main className="grid min-h-[calc(100vh-36px)] place-items-center px-4 py-10">
      <Card className="w-full max-w-md p-6 sm:p-8" aria-labelledby="pin-heading">
        <span
          aria-hidden="true"
          className="mb-4 grid size-12 place-items-center border-[3px] border-ink bg-primary shadow-brutal-sm"
        >
          <KeyRound className="size-6" />
        </span>
        <CardTitle id="pin-heading" className="text-3xl">
          {pinSet ? 'Enter host PIN' : 'Set host PIN'}
        </CardTitle>
        <CardDescription>
          {pinSet
            ? 'This PIN protects the host dashboard on this network.'
            : 'Choose a 4-8 digit PIN to protect the host dashboard on this network.'}
        </CardDescription>

        <form
          className="mt-5 flex flex-col gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            void submit()
          }}
        >
          <div>
            <label htmlFor="host-pin" className="mb-1 block font-sans text-sm font-bold">
              PIN
            </label>
            <Input
              id="host-pin"
              type="password"
              inputMode="numeric"
              autoComplete="current-password"
              autoFocus
              maxLength={8}
              value={pin}
              onChange={(e) => setPin(e.target.value.replace(/\D/g, ''))}
              disabled={phase === 'submitting'}
            />
          </div>
          {!pinSet && (
            <div>
              <label htmlFor="host-pin-confirm" className="mb-1 block font-sans text-sm font-bold">
                Confirm PIN
              </label>
              <Input
                id="host-pin-confirm"
                type="password"
                inputMode="numeric"
                autoComplete="new-password"
                maxLength={8}
                value={confirm}
                onChange={(e) => setConfirm(e.target.value.replace(/\D/g, ''))}
                disabled={phase === 'submitting'}
              />
            </div>
          )}

          {phase === 'error' && message && (
            <Alert variant="destructive">
              <CircleAlert aria-hidden="true" />
              <AlertDescription>{message}</AlertDescription>
            </Alert>
          )}

          <Button type="submit" size="lg" className="w-full" disabled={phase === 'submitting' || pin.length < 4}>
            {phase === 'submitting' ? 'Checking' : pinSet ? 'Unlock host' : 'Set PIN and open host'}
          </Button>
        </form>
      </Card>
    </main>
  )
}
