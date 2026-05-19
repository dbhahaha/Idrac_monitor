import { defineStore } from 'pinia'
import { login as apiLogin, getMe, logout as apiLogout } from '@/api/auth'
import { switchTenant as apiSwitchTenant } from '@/api/tenant'

interface UserInfo {
  id: number
  username: string
  nickname: string
  role: string
  email: string
  phone?: string
  must_change_pwd: boolean
  permissions?: string[]
  tenant_id?: number
  active_tenant_id?: number
}

interface TenantOption {
  id: number
  name: string
}

export const useUserStore = defineStore('user', {
  state: () => ({
    token: localStorage.getItem('access_token') || '',
    info: null as UserInfo | null,
    tenants: [] as TenantOption[],
    currentTenant: Number(localStorage.getItem('tenant_id') || 0)
  }),
  getters: {
    isLoggedIn: (s) => !!s.token,
    isSuperAdmin: (s) => s.info?.role === 'super_admin',
    permissions: (s) => s.info?.permissions || []
  },
  actions: {
    async login(username: string, password: string) {
      const data = await apiLogin(username, password)
      this.applyAuth(data)
      return data
    },
    applyAuth(data: any) {
      this.token = data.access_token
      localStorage.setItem('access_token', data.access_token)
      localStorage.setItem('refresh_token', data.refresh_token)
      this.info = {
        ...data.user,
        must_change_pwd: data.must_change_pwd ?? false,
        phone: ''
      }
      if (data.user?.tenant_id != null && data.user.tenant_id !== undefined) {
        this.currentTenant = Number(data.user.tenant_id)
        localStorage.setItem('tenant_id', String(this.currentTenant))
      }
    },
    async switchTenantCtx(tenantId: number) {
      const data = await apiSwitchTenant(tenantId)
      this.token = data.access_token
      localStorage.setItem('access_token', data.access_token)
      localStorage.setItem('refresh_token', data.refresh_token)
      this.currentTenant = data.tenant_id
      localStorage.setItem('tenant_id', String(data.tenant_id))
      await this.fetchMe()
    },
    setTenantList(list: TenantOption[], current: number) {
      this.tenants = list
      this.currentTenant = current
      localStorage.setItem('tenant_id', String(current))
    },
    async fetchMe() {
      const me = await getMe()
      this.info = me as UserInfo
      const m = me as UserInfo & { active_tenant_id?: number }
      if (m.active_tenant_id != null) {
        this.currentTenant = Number(m.active_tenant_id)
        localStorage.setItem('tenant_id', String(this.currentTenant))
      }
      return this.info
    },
    async logout() {
      try {
        await apiLogout()
      } catch {
        /* ignore */
      }
      this.token = ''
      this.info = null
      this.tenants = []
      this.currentTenant = 0
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      localStorage.removeItem('tenant_id')
    }
  }
})
