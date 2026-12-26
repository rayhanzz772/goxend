import { create } from 'zustand'

import { getHealth, type HealthData } from '../lib/api'

interface HealthState extends Partial<HealthData> {
  loading: boolean
  error: string | null
  fetchHealth: () => Promise<void>
}

export const useHealthStore = create<HealthState>((set) => ({
  loading: false,
  error: null,
  fetchHealth: async () => {
    set({ loading: true, error: null })
    try {
      const data = await getHealth()
      set({ ...data, loading: false })
    } catch (e) {
      set({ loading: false, error: e instanceof Error ? e.message : 'unknown error' })
    }
  },
}))
