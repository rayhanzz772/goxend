import { create } from 'zustand'

import {
  ApiError,
  createPairing,
  deleteDevice,
  eventsURL,
  getMe,
  listDevices,
  type Device,
  type PairingCreated,
} from '../lib/api'
import { useTransfersStore, type TransferEventData } from './transfers'

interface BridgeEvent {
  type: string
  timestamp: string
  data: { device_id?: string } & Partial<TransferEventData>
}

export type ConnectionState = 'connecting' | 'online' | 'offline'

interface DevicesState {
  devices: Device[]
  pairing: PairingCreated | null
  me: Device | null
  revoked: boolean
  loading: boolean
  error: string | null
  connection: ConnectionState
  fetchDevices: () => Promise<void>
  createPairing: () => Promise<void>
  revoke: (id: string) => Promise<void>
  fetchMe: () => Promise<boolean>
  connectEvents: () => void
  disconnectEvents: () => void
}

let socket: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let heartbeatTimer: ReturnType<typeof setInterval> | null = null
let pongTimer: ReturnType<typeof setTimeout> | null = null
let awaitingPong = false
let attempts = 0
let intentionalClose = false
let listenersRegistered = false
let connectFn: (() => void) | null = null

function stopHeartbeat() {
  if (heartbeatTimer) clearInterval(heartbeatTimer)
  if (pongTimer) clearTimeout(pongTimer)
  heartbeatTimer = null
  pongTimer = null
  awaitingPong = false
}

export const useDevicesStore = create<DevicesState>((set, get) => ({
  devices: [],
  pairing: null,
  me: null,
  revoked: false,
  loading: false,
  error: null,
  connection: 'connecting',

  fetchDevices: async () => {
    try {
      set({ devices: (await listDevices()) ?? [], error: null })
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to load devices' })
    }
  },

  createPairing: async () => {
    set({ loading: true, error: null })
    try {
      set({ pairing: await createPairing(), loading: false })
    } catch (e) {
      set({ loading: false, error: e instanceof Error ? e.message : 'failed to create pairing' })
    }
  },

  revoke: async (id) => {
    try {
      await deleteDevice(id)
      set((s) =>
        s.me?.id === id
          ? { devices: s.devices.filter((d) => d.id !== id), me: null, revoked: true }
          : { devices: s.devices.filter((d) => d.id !== id) },
      )
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to revoke device' })
    }
  },

  fetchMe: async () => {
    try {
      set({ me: await getMe(), revoked: false })
      return true
    } catch (e) {
      if (e instanceof ApiError && e.status === 401 && get().me) {
        set({ me: null, revoked: true })
      } else {
        set({ me: null })
      }
      return false
    }
  },

  connectEvents: () => {
    if (socket && socket.readyState <= WebSocket.OPEN) return
    intentionalClose = false

    const startHeartbeat = () => {
      stopHeartbeat()
      heartbeatTimer = setInterval(() => {
        if (!socket || socket.readyState !== WebSocket.OPEN) return
        if (awaitingPong) {
          socket.close()
          return
        }
        awaitingPong = true
        socket.send(JSON.stringify({ type: 'ping' }))
        pongTimer = setTimeout(() => {
          if (awaitingPong) socket?.close()
        }, 10000)
      }, 25000)
    }

    const connect = () => {
      set({ connection: 'connecting' })
      socket = new WebSocket(eventsURL())
      socket.onopen = () => {
        attempts = 0
        set({ connection: 'online' })
        startHeartbeat()
        // Resync all state after (re)connect.
        void get().fetchDevices()
        void get().fetchMe()
        void useTransfersStore.getState().fetchTransfers()
      }
      socket.onmessage = (ev) => {
        try {
          const event = JSON.parse(ev.data as string) as BridgeEvent
          if (event.type === 'pong') {
            awaitingPong = false
            return
          }
          if (event.type === 'device.revoked') {
            const me = get().me
            if (me && event.data.device_id === me.id) {
              set({ me: null, revoked: true })
            }
          }
          if (
            event.type === 'device.connected' ||
            event.type === 'device.disconnected' ||
            event.type === 'device.revoked'
          ) {
            void get().fetchDevices()
          }
          if (event.type.startsWith('transfer.') && event.data.transfer) {
            useTransfersStore.getState().applyEvent(event.data as TransferEventData)
          }
          if (event.type === 'host.network_changed') {
            // Fresh QR for the new address (invalidates the previous pairing session).
            void get().createPairing()
          }
        } catch {
          // ignore malformed events
        }
      }
      socket.onclose = () => {
        stopHeartbeat()
        socket = null
        if (intentionalClose) return
        set({ connection: 'offline' })
        attempts++
        const base = Math.min(1000 * 2 ** attempts, 30000)
        const delay = base * (0.8 + Math.random() * 0.4) // ±20% jitter
        reconnectTimer = setTimeout(connect, delay)
      }
    }
    connectFn = connect

    if (!listenersRegistered) {
      listenersRegistered = true
      const reconnectNow = () => {
        if (intentionalClose || !connectFn) return
        if (reconnectTimer) clearTimeout(reconnectTimer)
        attempts = 0
        if (socket && socket.readyState <= WebSocket.OPEN) {
          socket.close() // onclose schedules the retry
        } else {
          connectFn()
        }
      }
      window.addEventListener('online', reconnectNow)
      document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible' && (!socket || socket.readyState > WebSocket.OPEN)) {
          reconnectNow()
        }
      })
    }
    connect()
  },

  disconnectEvents: () => {
    intentionalClose = true
    stopHeartbeat()
    if (reconnectTimer) clearTimeout(reconnectTimer)
    socket?.close()
    socket = null
    set({ connection: 'offline' })
  },
}))
