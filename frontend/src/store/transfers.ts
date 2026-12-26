import { create } from 'zustand'

import {
  acceptTransfer,
  cancelTransfer,
  clearHistory as clearHistoryAPI,
  createTransfer,
  listTransfers,
  rejectTransfer,
  type Transfer,
} from '../lib/api'
import { abortUpload, uploadContent } from '../lib/upload'

export interface TransferProgress {
  bytes: number
  total: number
  percentage: number
}

export interface TransferEventData {
  transfer: Transfer
  bytes_transferred: number
  total_bytes: number
  percentage: number
  status: string
}

interface TransfersState {
  transfers: Transfer[]
  progress: Record<string, TransferProgress>
  files: Record<string, File>
  uploadingID: string | null
  error: string | null
  fetchTransfers: () => Promise<void>
  sendFile: (recipientID: string, file: File) => Promise<void>
  setFile: (id: string, file: File) => void
  accept: (id: string) => Promise<void>
  reject: (id: string) => Promise<void>
  cancel: (id: string) => Promise<void>
  clearHistory: () => Promise<void>
  uploadNow: (id: string) => Promise<void>
  applyEvent: (data: TransferEventData) => void
}

function upsert(list: Transfer[], t: Transfer): Transfer[] {
  const i = list.findIndex((x) => x.id === t.id)
  if (i === -1) return [t, ...list]
  const next = list.slice()
  next[i] = t
  return next
}

export const useTransfersStore = create<TransfersState>((set, get) => ({
  transfers: [],
  progress: {},
  files: {},
  uploadingID: null,
  error: null,

  fetchTransfers: async () => {
    try {
      set({ transfers: (await listTransfers()) ?? [], error: null })
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to load transfers' })
    }
  },

  sendFile: async (recipientID, file) => {
    try {
      const t = await createTransfer(recipientID, file)
      set((s) => ({
        transfers: upsert(s.transfers, t),
        files: { ...s.files, [t.id]: file },
        error: null,
      }))
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to create transfer' })
    }
  },

  setFile: (id, file) => set((s) => ({ files: { ...s.files, [id]: file } })),

  accept: async (id) => {
    try {
      const t = await acceptTransfer(id)
      set((s) => ({ transfers: upsert(s.transfers, t), error: null }))
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to accept transfer' })
    }
  },

  reject: async (id) => {
    try {
      const t = await rejectTransfer(id)
      set((s) => ({ transfers: upsert(s.transfers, t), error: null }))
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to reject transfer' })
    }
  },

  clearHistory: async () => {
    try {
      const terminal = new Set(['completed', 'failed', 'rejected', 'cancelled'])
      await clearHistoryAPI()
      set((s) => {
        const kept = s.transfers.filter((t) => !terminal.has(t.status))
        const files = { ...s.files }
        for (const t of s.transfers) {
          if (terminal.has(t.status)) delete files[t.id]
        }
        return { transfers: kept, files, error: null }
      })
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to clear history' })
    }
  },

  cancel: async (id) => {
    abortUpload(id)
    try {
      const t = await cancelTransfer(id)
      set((s) => ({ transfers: upsert(s.transfers, t), error: null }))
    } catch (e) {
      set({ error: e instanceof Error ? e.message : 'failed to cancel transfer' })
    }
  },

  uploadNow: async (id) => {
    const file = get().files[id]
    if (!file) {
      set({ error: 'Select the file again to upload it.' })
      return
    }
    set({ uploadingID: id, error: null })
    try {
      const t = await uploadContent(id, file, (loaded, total) => {
        set((s) => ({
          progress: {
            ...s.progress,
            [id]: { bytes: loaded, total, percentage: total > 0 ? (loaded / total) * 100 : 0 },
          },
        }))
      })
      set((s) => ({ transfers: upsert(s.transfers, t), uploadingID: null }))
    } catch (e) {
      // Cancellation already updated state via the cancel action/WS event.
      set((s) => ({ uploadingID: null, error: s.uploadingID === id ? (e instanceof Error ? e.message : 'upload failed') : s.error }))
      void get().fetchTransfers()
    }
  },

  applyEvent: (data) => {
    if (!data?.transfer) return
    set((s) => ({
      transfers: upsert(s.transfers, data.transfer),
      progress:
        data.bytes_transferred > 0
          ? {
              ...s.progress,
              [data.transfer.id]: {
                bytes: data.bytes_transferred,
                total: data.total_bytes,
                percentage: data.percentage,
              },
            }
          : s.progress,
    }))
  },
}))
