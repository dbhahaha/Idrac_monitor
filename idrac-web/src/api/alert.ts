import { get, post } from '@/utils/request'

export interface AlertItem {
  id: number
  server_id: number
  bmc_ip: string
  hostname: string
  source: string
  severity: string
  fingerprint: string
  title: string
  message: string
  status: string
  first_at: string
  last_at: string
  count: number
  ack_by: string
  ack_at: string | null
  resolved_at: string | null
}

export interface AlertListResp {
  list: AlertItem[]
  total: number
}

export interface AlertStats {
  firing: number
  critical: number
  warning: number
  today: number
}

export function listAlerts(params: {
  page: number
  size: number
  status?: string
  severity?: string
  server_id?: number
  keyword?: string
}) {
  return get<AlertListResp>('/alerts', params)
}

export function statsAlert() {
  return get<AlertStats>('/alerts/stats')
}

export function ackAlert(id: number) {
  return post(`/alerts/${id}/ack`)
}

export function resolveAlert(id: number) {
  return post(`/alerts/${id}/resolve`)
}
