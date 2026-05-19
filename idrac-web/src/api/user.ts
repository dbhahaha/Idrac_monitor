import { get, post, put, del } from '@/utils/request'

export interface UserItem {
  id: number
  username: string
  nickname: string
  email: string
  phone: string
  role: string
  status: number
  must_change_pwd: boolean
  last_login_at: string | null
  last_login_ip: string
  remark: string
  created_at: string
}

export interface UserListResp {
  list: UserItem[]
  total: number
}

export function listUsers(params: { page: number; size: number; keyword?: string }) {
  return get<UserListResp>('/users', params)
}

export function createUser(data: {
  username: string
  password: string
  nickname?: string
  email?: string
  phone?: string
  role?: string
  remark?: string
}) {
  return post<{ id: number }>('/users', data)
}

export function updateUser(
  id: number,
  data: {
    nickname?: string
    email?: string
    phone?: string
    role?: string
    status?: number
    remark?: string
  }
) {
  return put(`/users/${id}`, data)
}

export function resetUserPassword(id: number, new_password: string) {
  return post(`/users/${id}/reset-password`, { new_password })
}

export function deleteUser(id: number) {
  return del(`/users/${id}`)
}
