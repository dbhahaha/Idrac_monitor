import { useUserStore } from '@/stores/user'

/** 判断当前用户是否拥有指定权限（或权限列表中任一） */
export function can(perm: string | string[]): boolean {
  const store = useUserStore()
  if (!store.info) return false
  // super_admin 拥有所有权限
  if (store.info.role === 'super_admin') return true
  const perms = store.info.permissions || []
  if (Array.isArray(perm)) {
    return perm.some((p) => perms.includes(p))
  }
  return perms.includes(perm)
}

export function hasRole(role: string | string[]): boolean {
  const store = useUserStore()
  if (!store.info) return false
  const r = store.info.role
  if (Array.isArray(role)) {
    return role.includes(r)
  }
  return r === role
}
