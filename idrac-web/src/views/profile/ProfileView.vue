<template>
  <el-row :gutter="16">
    <el-col :span="12">
      <el-card header="个人信息">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="用户名">
            {{ userStore.info?.username }}
          </el-descriptions-item>
          <el-descriptions-item label="昵称">
            {{ userStore.info?.nickname || '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="角色">
            {{ roleName(userStore.info?.role) }}
          </el-descriptions-item>
          <el-descriptions-item label="邮箱">
            {{ userStore.info?.email || '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="手机">
            {{ userStore.info?.phone || '-' }}
          </el-descriptions-item>
        </el-descriptions>
      </el-card>
    </el-col>
    <el-col :span="12">
      <el-card header="修改密码">
        <el-form
          ref="formRef"
          :model="form"
          :rules="rules"
          label-width="100px"
        >
          <el-form-item label="原密码" prop="oldPassword">
            <el-input v-model="form.oldPassword" type="password" show-password />
          </el-form-item>
          <el-form-item label="新密码" prop="newPassword">
            <el-input v-model="form.newPassword" type="password" show-password />
          </el-form-item>
          <el-form-item label="确认新密码" prop="confirmPassword">
            <el-input v-model="form.confirmPassword" type="password" show-password />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="submitting" @click="onSubmit">
              修改密码
            </el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </el-col>
  </el-row>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { changePassword } from '@/api/auth'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const formRef = ref<FormInstance>()
const form = reactive({ oldPassword: '', newPassword: '', confirmPassword: '' })
const submitting = ref(false)

const rules: FormRules = {
  oldPassword: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 8, message: '新密码不少于 8 位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_r, v, cb) => {
        if (v !== form.newPassword) cb(new Error('两次输入不一致'))
        else cb()
      },
      trigger: 'blur'
    }
  ]
}

async function onSubmit() {
  if (!formRef.value) return
  const ok = await formRef.value.validate().catch(() => false)
  if (!ok) return
  submitting.value = true
  try {
    await changePassword(form.oldPassword, form.newPassword)
    ElMessage.success('修改成功，请使用新密码登录')
    userStore.logout().then(() => (location.href = '/login'))
  } finally {
    submitting.value = false
  }
}

function roleName(r?: string) {
  switch (r) {
    case 'super_admin': return '超级管理员'
    case 'ops_admin': return '运维管理员'
    case 'operator': return '运维操作员'
    case 'viewer': return '只读用户'
    default: return r || '-'
  }
}
</script>
