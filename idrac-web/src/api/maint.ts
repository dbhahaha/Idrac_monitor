import { get, post, put, del } from '@/utils/request'

export interface MaintRecord {
  id: number
  server_id: number
  vendor: string
  level: string
  contract: string
  start_at: string | null
  end_at: string | null
  cost: number
  attachments: string
  remark: string
  created_at: string
}

export interface ExpiringServer {
  id: number
  hostname: string
  bmc_ip: string
  vendor: string
  level: string
  warranty_end: string
  days_left: number
}

export const maintApi = {
  list: (server_id?: number, page = 1, size = 20) =>
    get<{ list: MaintRecord[]; total: number }>('/maint', { server_id, page, size }),
  create: (d: Partial<MaintRecord>) => post<{ id: number }>('/maint', d),
  update: (id: number, d: Partial<MaintRecord>) => put(`/maint/${id}`, d),
  remove: (id: number) => del(`/maint/${id}`),
  expiring: (days = 90) => get<{ list: ExpiringServer[] }>('/maint/expiring', { days })
}
