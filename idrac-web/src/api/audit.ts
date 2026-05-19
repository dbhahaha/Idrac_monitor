import { get } from '@/utils/request'

export interface AuditLog {
  id: number
  user_id: number
  username: string
  method: string
  path: string
  query: string
  body: string
  status: number
  ip: string
  user_agent: string
  latency_ms: number
  action: string
  error: string
  created_at: string
}

export interface AuditListParams {
  page?: number
  size?: number
  keyword?: string
  username?: string
  action?: string
}

export const auditApi = {
  list: (p: AuditListParams = {}) =>
    get<{ list: AuditLog[]; total: number }>('/audit-logs', p as any)
}
