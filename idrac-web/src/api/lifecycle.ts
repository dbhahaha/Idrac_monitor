import { get, post } from '@/utils/request'

export interface LifecycleTicket {
  id: number
  tenant_id: number
  server_id: number
  type: 'online' | 'offline' | 'maintenance'
  status: 'pending' | 'approved' | 'executed' | 'rejected' | 'canceled'
  requester_id: number
  requester_name: string
  approver_id: number
  approver_name: string
  approved_at: string
  reject_reason: string
  executor_id: number
  executor_name: string
  executed_at: string
  target_rack_id: number
  target_u_start: number
  target_u_height: number
  reason: string
  remark: string
  created_at: string
}

export function listTickets(params: {
  page?: number
  size?: number
  status?: string
  type?: string
  server_id?: number
}) {
  return get<{ list: LifecycleTicket[]; total: number }>('/lifecycle/tickets', params)
}

export function createTicket(body: {
  server_id: number
  type: string
  target_rack_id?: number
  target_u_start?: number
  target_u_height?: number
  reason?: string
  remark?: string
}) {
  return post('/lifecycle/tickets', body)
}

export function approveTicket(id: number) {
  return post(`/lifecycle/tickets/${id}/approve`)
}

export function rejectTicket(id: number, reason: string) {
  return post(`/lifecycle/tickets/${id}/reject`, { reason })
}

export function executeTicket(id: number) {
  return post(`/lifecycle/tickets/${id}/execute`)
}

export function cancelTicket(id: number) {
  return post(`/lifecycle/tickets/${id}/cancel`)
}
