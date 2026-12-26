const baseURL = import.meta.env.VITE_API_BASE_URL ?? ''

export interface HealthData {
  status: string
  name: string
  version: string
}

export interface Device {
  id: string
  name: string
  platform: string
  device_type: string
  created_at: string
  last_seen_at: string
  connected: boolean
}

export interface PairingCreated {
  pairing_url: string
  pairing_urls?: string[]
  certificate_fingerprint?: string
  expires_at: string
}

export interface HostStatus {
  pin_set: boolean
  authenticated: boolean
}

export function getHostStatus(): Promise<HostStatus> {
  return request<HostStatus>('/api/v1/host/status')
}

export function setupHostPIN(pin: string): Promise<{ authenticated: boolean }> {
  return request('/api/v1/host/setup', { method: 'POST', body: JSON.stringify({ pin }) })
}

export function authHostPIN(pin: string): Promise<{ authenticated: boolean }> {
  return request('/api/v1/host/auth', { method: 'POST', body: JSON.stringify({ pin }) })
}

export function logoutHost(): Promise<{ authenticated: boolean }> {
  return request('/api/v1/host/logout', { method: 'POST' })
}

export class ApiError extends Error {
  status: number
  code: string
  constructor(status: number, code: string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

interface Envelope<T> {
  success: boolean
  message: string
  data: T
  error?: { code: string }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(`${baseURL}${path}`, {
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      ...init,
    })
  } catch (e) {
    throw new ApiError(0, 'NETWORK_ERROR', e instanceof Error ? e.message : 'network error')
  }
  const body = (await res.json().catch(() => null)) as Envelope<T> | null
  if (!res.ok || !body?.success) {
    throw new ApiError(
      res.status,
      body?.error?.code ?? 'INTERNAL_SERVER_ERROR',
      body?.message ?? `request failed: ${res.status}`,
    )
  }
  return body.data
}

export function getHealth(signal?: AbortSignal): Promise<HealthData> {
  return request<HealthData>('/api/v1/health', { signal })
}

export function createPairing(): Promise<PairingCreated> {
  return request<PairingCreated>('/api/v1/pairing', { method: 'POST' })
}

export function joinPairing(token: string, name: string, platform: string, deviceType: string): Promise<Device> {
  return request<Device>('/api/v1/pairing/join', {
    method: 'POST',
    body: JSON.stringify({ token, name, platform, device_type: deviceType }),
  })
}

export function listDevices(): Promise<Device[]> {
  return request<Device[]>('/api/v1/devices')
}

export function getMe(): Promise<Device> {
  return request<Device>('/api/v1/devices/me')
}

export function deleteDevice(id: string): Promise<{ id: string }> {
  return request<{ id: string }>(`/api/v1/devices/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

export type TransferStatus =
  | 'pending'
  | 'accepted'
  | 'transferring'
  | 'completed'
  | 'rejected'
  | 'cancelled'
  | 'failed'

export interface Transfer {
  id: string
  sender_id: string
  recipient_id: string
  file_name: string
  file_size: number
  mime_type: string
  sha256?: string
  status: TransferStatus
  created_at: string
  updated_at: string
  started_at?: string
  completed_at?: string
  failure_reason?: string
}

export function createTransfer(recipientID: string, file: File): Promise<Transfer> {
  return request<Transfer>('/api/v1/transfers', {
    method: 'POST',
    body: JSON.stringify({
      recipient_id: recipientID,
      file_name: file.name,
      file_size: file.size,
      mime_type: file.type || 'application/octet-stream',
    }),
  })
}

export function listTransfers(): Promise<Transfer[]> {
  return request<Transfer[]>('/api/v1/transfers')
}

export function acceptTransfer(id: string): Promise<Transfer> {
  return request<Transfer>(`/api/v1/transfers/${id}/accept`, { method: 'POST' })
}

export function rejectTransfer(id: string): Promise<Transfer> {
  return request<Transfer>(`/api/v1/transfers/${id}/reject`, { method: 'POST' })
}

export function cancelTransfer(id: string): Promise<Transfer> {
  return request<Transfer>(`/api/v1/transfers/${id}`, { method: 'DELETE' })
}

export function clearHistory(): Promise<{ deleted: number }> {
  return request<{ deleted: number }>('/api/v1/history', { method: 'DELETE' })
}

export function transferContentURL(id: string): string {
  return `${baseURL}/api/v1/transfers/${id}/content`
}

export function eventsURL(): string {
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws'
  return `${proto}://${window.location.host}/api/v1/events`
}
