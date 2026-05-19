import { post, get } from '@/utils/request'

export interface LoginResp {
  access_token: string
  refresh_token: string
  must_change_pwd: boolean
  user: {
    id: number
    username: string
    nickname: string
    role: string
    email: string
  }
}

export function login(username: string, password: string) {
  return post<LoginResp>('/auth/login', { username, password })
}

export function getMe() {
  return get<{
    id: number
    username: string
    nickname: string
    role: string
    email: string
    phone: string
    must_change_pwd: boolean
    tenant_id?: number
    active_tenant_id?: number
    permissions?: string[]
  }>('/auth/me')
}

export function logout() {
  return post('/auth/logout')
}

export function changePassword(old_password: string, new_password: string) {
  return post('/auth/change-password', { old_password, new_password })
}
