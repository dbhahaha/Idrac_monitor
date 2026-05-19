import { get, post, put, del } from '@/utils/request'

export interface AlertRule {
  id: number
  name: string
  enabled: boolean
  target: string
  sensor_name: string
  op: string
  threshold: number
  status_eq: string
  severity: string
  brand_filter: string
  tags_filter: string
  remark: string
  created_at: string
}

export const ruleApi = {
  list: (page = 1, size = 50) => get<{ list: AlertRule[]; total: number }>('/alert-rules', { page, size }),
  create: (d: Partial<AlertRule>) => post<{ id: number }>('/alert-rules', d),
  update: (id: number, d: Partial<AlertRule>) => put(`/alert-rules/${id}`, d),
  remove: (id: number) => del(`/alert-rules/${id}`)
}
