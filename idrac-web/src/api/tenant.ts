import { get, post, put, del } from '@/utils/request'

export interface Tenant {
  id: number
  name: string
  code: string
  status: number
  remark: string
}

export function listTenants() {
  return get<{ list: Tenant[] }>('/tenants')
}

export function createTenant(t: Partial<Tenant>) {
  return post('/tenants', t)
}

export function updateTenant(id: number, t: Partial<Tenant>) {
  return put(`/tenants/${id}`, t)
}

export function deleteTenant(id: number) {
  return del(`/tenants/${id}`)
}

export function myTenants() {
  return get<{ list: Tenant[]; current: number }>('/my-tenants')
}

export function switchTenant(tenant_id: number) {
  return post<{ access_token: string; refresh_token: string; tenant_id: number }>(
    '/switch-tenant',
    { tenant_id }
  )
}
