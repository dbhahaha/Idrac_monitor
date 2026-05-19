import { get, post, put, del } from '@/utils/request'

export interface PublicProvider {
  id: number
  name: string
  type: 'ldap' | 'oidc'
}

export interface SSOProvider {
  id: number
  name: string
  type: 'ldap' | 'oidc'
  enabled: boolean
  default_role: string
  default_tenant_id: number
  config: string
  remark: string
}

export function listEnabledProviders() {
  return get<PublicProvider[]>('/sso/providers')
}

export function ldapLogin(provider_id: number, username: string, password: string) {
  return post<{
    access_token: string
    refresh_token: string
    user: any
    must_change_pwd: boolean
  }>('/sso/ldap-login', { provider_id, username, password })
}

export function listProviders() {
  return get<{ list: SSOProvider[] }>('/sso-providers')
}

export function createProvider(p: Partial<SSOProvider>) {
  return post('/sso-providers', p)
}

export function updateProvider(id: number, p: Partial<SSOProvider>) {
  return put(`/sso-providers/${id}`, p)
}

export function deleteProvider(id: number) {
  return del(`/sso-providers/${id}`)
}

// 重定向到后端 OIDC 入口
export function oidcRedirectUrl(provider: number, redirect: string) {
  const params = new URLSearchParams({ provider: String(provider), redirect })
  return `/api/v1/sso/redirect?${params.toString()}`
}
