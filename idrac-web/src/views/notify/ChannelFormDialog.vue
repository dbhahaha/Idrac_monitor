<template>
  <el-dialog
    :model-value="modelValue"
    :title="editing ? '编辑通道' : '新增通道'"
    width="640"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="onOpen"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
      <el-form-item label="名称" prop="name">
        <el-input v-model="form.name" placeholder="例如：运维总线钉钉群" />
      </el-form-item>
      <el-form-item label="类型" prop="type">
        <el-select v-model="form.type" :disabled="!!editing" style="width: 200px">
          <el-option label="邮件" value="email" />
          <el-option label="钉钉机器人" value="dingtalk" />
          <el-option label="企业微信机器人" value="wecom" />
          <el-option label="飞书机器人" value="feishu" />
          <el-option label="通用 Webhook" value="webhook" />
          <el-option label="短信（通用 HTTP）" value="sms" />
          <el-option label="语音电话（通用 HTTP）" value="voice" />
        </el-select>
      </el-form-item>
      <el-form-item label="启用">
        <el-switch v-model="form.enabled" />
      </el-form-item>
      <el-form-item label="最低级别" prop="min_severity">
        <el-select v-model="form.min_severity" style="width: 200px">
          <el-option label="信息（info）及以上" value="info" />
          <el-option label="警告（warning）及以上" value="warning" />
          <el-option label="严重（critical）" value="critical" />
        </el-select>
      </el-form-item>

      <!-- 邮件配置 -->
      <template v-if="form.type === 'email'">
        <el-divider content-position="left">SMTP 配置</el-divider>
        <el-form-item label="SMTP 主机" prop="email_host">
          <el-input v-model="email.host" placeholder="smtp.example.com" />
        </el-form-item>
        <el-form-item label="端口">
          <el-input-number v-model="email.port" :min="1" :max="65535" />
        </el-form-item>
        <el-form-item label="用户名">
          <el-input v-model="email.username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="email.password" type="password" show-password />
        </el-form-item>
        <el-form-item label="发件人" prop="email_from">
          <el-input v-model="email.from" placeholder='例如 "iDRAC 监控 <noreply@example.com>"' />
        </el-form-item>
        <el-form-item label="收件人">
          <el-input
            v-model="emailTo"
            type="textarea"
            :rows="2"
            placeholder="多个邮箱，逗号或换行分隔"
          />
        </el-form-item>
        <el-form-item label="SSL/TLS">
          <el-checkbox v-model="email.use_ssl">使用 SSL（465 端口）</el-checkbox>
          <el-checkbox v-model="email.use_tls" style="margin-left: 16px">使用 STARTTLS</el-checkbox>
        </el-form-item>
      </template>

      <!-- 钉钉配置 -->
      <template v-if="form.type === 'dingtalk'">
        <el-divider content-position="left">钉钉机器人配置</el-divider>
        <el-form-item label="Webhook" prop="ding_webhook">
          <el-input
            v-model="ding.webhook"
            placeholder="https://oapi.dingtalk.com/robot/send?access_token=..."
          />
        </el-form-item>
        <el-form-item label="加签 Secret">
          <el-input v-model="ding.secret" placeholder="留空则不加签" />
        </el-form-item>
        <el-form-item label="@手机号">
          <el-input v-model="dingAt" placeholder="逗号分隔，可留空" />
        </el-form-item>
        <el-form-item label="@所有人">
          <el-switch v-model="ding.at_all" />
        </el-form-item>
      </template>

      <!-- 企业微信 -->
      <template v-if="form.type === 'wecom'">
        <el-divider content-position="left">企业微信机器人配置</el-divider>
        <el-form-item label="Webhook" prop="wecom_webhook">
          <el-input v-model="wecom.webhook"
            placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..." />
        </el-form-item>
        <el-form-item label="@手机号">
          <el-input v-model="wecomAt" placeholder="逗号分隔，可留空" />
        </el-form-item>
        <el-form-item label="@所有人">
          <el-switch v-model="wecom.mentioned_all" />
        </el-form-item>
      </template>

      <!-- 飞书 -->
      <template v-if="form.type === 'feishu'">
        <el-divider content-position="left">飞书机器人配置</el-divider>
        <el-form-item label="Webhook" prop="feishu_webhook">
          <el-input v-model="feishu.webhook"
            placeholder="https://open.feishu.cn/open-apis/bot/v2/hook/..." />
        </el-form-item>
        <el-form-item label="加签 Secret">
          <el-input v-model="feishu.secret" placeholder="留空则不加签" />
        </el-form-item>
      </template>

      <!-- 短信 / 语音 -->
      <template v-if="form.type === 'sms' || form.type === 'voice'">
        <el-divider content-position="left">
          {{ form.type === 'voice' ? '语音网关' : '短信网关' }}配置（通用 HTTP）
        </el-divider>
        <el-form-item label="URL" prop="sms_url">
          <el-input v-model="sms.url"
            :placeholder="form.type === 'voice'
              ? 'https://your-voice-gw/call'
              : 'https://your-sms-gw/send'" />
        </el-form-item>
        <el-form-item label="Method">
          <el-select v-model="sms.method" style="width: 160px">
            <el-option label="POST" value="POST" />
            <el-option label="GET" value="GET" />
          </el-select>
        </el-form-item>
        <el-form-item label="Content-Type">
          <el-select v-model="sms.content_type" style="width: 280px">
            <el-option label="application/json" value="application/json" />
            <el-option label="application/x-www-form-urlencoded"
              value="application/x-www-form-urlencoded" />
          </el-select>
        </el-form-item>
        <el-form-item label="接收手机号" prop="sms_phones">
          <el-input v-model="smsPhones" type="textarea" :rows="2"
            placeholder="多个手机号，逗号或换行分隔" />
        </el-form-item>
        <el-form-item label="自定义 Header">
          <el-input v-model="smsHeaders" type="textarea" :rows="3"
            placeholder="每行一个，格式：Key: Value" />
        </el-form-item>
        <el-form-item label="Body 模板">
          <el-input v-model="sms.body_tpl" type="textarea" :rows="6"
            :placeholder='form.type === "voice"
              ? `{\"to\": \"\${phone}\", \"text\": \"\${title}，主机\${hostname}\"}`
              : `{\"phone\": \"\${phone}\", \"content\": \"\${message}\"}`' />
        </el-form-item>
        <el-alert type="info" :closable="false" style="margin-bottom: 12px">
          可用占位符：${phone} ${message} ${title} ${severity} ${hostname} ${bmc_ip} ${time}
        </el-alert>
      </template>

      <!-- 通用 Webhook -->
      <template v-if="form.type === 'webhook'">
        <el-divider content-position="left">通用 Webhook 配置</el-divider>
        <el-form-item label="URL" prop="webhook_url">
          <el-input v-model="webhook.url" placeholder="https://your-server/alert" />
        </el-form-item>
        <el-form-item label="Method">
          <el-select v-model="webhook.method" style="width: 160px">
            <el-option label="POST" value="POST" />
            <el-option label="PUT" value="PUT" />
          </el-select>
        </el-form-item>
        <el-form-item label="自定义 Header">
          <el-input v-model="webhookHeaders" type="textarea" :rows="3"
            placeholder="每行一个，格式：Key: Value" />
        </el-form-item>
      </template>

      <el-divider />
      <el-form-item label="备注">
        <el-input v-model="form.remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="onSubmit">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { createChannel, updateChannel, type ChannelItem } from '@/api/notify'

const props = defineProps<{
  modelValue: boolean
  editing: ChannelItem | null
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'saved'): void
}>()

const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive({
  name: '',
  type: 'email',
  enabled: true,
  min_severity: 'warning',
  remark: ''
})
const email = reactive({
  host: '',
  port: 465,
  username: '',
  password: '',
  from: '',
  use_ssl: true,
  use_tls: false
})
const emailTo = ref('')
const ding = reactive({
  webhook: '',
  secret: '',
  at_all: false
})
const dingAt = ref('')
const wecom = reactive({ webhook: '', mentioned_all: false })
const wecomAt = ref('')
const feishu = reactive({ webhook: '', secret: '' })
const webhook = reactive({ url: '', method: 'POST' })
const webhookHeaders = ref('')
const sms = reactive({
  url: '',
  method: 'POST',
  content_type: 'application/json',
  body_tpl: ''
})
const smsPhones = ref('')
const smsHeaders = ref('')

const rules: FormRules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  type: [{ required: true, trigger: 'change' }],
  min_severity: [{ required: true, trigger: 'change' }],
  email_host: [
    {
      validator: (_r, _v, cb) => {
        if (form.type === 'email' && !email.host) cb(new Error('请填写 SMTP 主机'))
        else cb()
      },
      trigger: 'blur'
    }
  ],
  email_from: [
    {
      validator: (_r, _v, cb) => {
        if (form.type === 'email' && !email.from) cb(new Error('请填写发件人'))
        else cb()
      },
      trigger: 'blur'
    }
  ],
  ding_webhook: [
    {
      validator: (_r, _v, cb) => {
        if (form.type === 'dingtalk' && !ding.webhook) cb(new Error('请填写 Webhook'))
        else cb()
      },
      trigger: 'blur'
    }
  ],
  wecom_webhook: [
    {
      validator: (_r, _v, cb) => {
        if (form.type === 'wecom' && !wecom.webhook) cb(new Error('请填写 Webhook'))
        else cb()
      },
      trigger: 'blur'
    }
  ],
  feishu_webhook: [
    {
      validator: (_r, _v, cb) => {
        if (form.type === 'feishu' && !feishu.webhook) cb(new Error('请填写 Webhook'))
        else cb()
      },
      trigger: 'blur'
    }
  ],
  webhook_url: [
    {
      validator: (_r, _v, cb) => {
        if (form.type === 'webhook' && !webhook.url) cb(new Error('请填写 URL'))
        else cb()
      },
      trigger: 'blur'
    }
  ],
  sms_url: [
    {
      validator: (_r, _v, cb) => {
        if ((form.type === 'sms' || form.type === 'voice') && !sms.url) cb(new Error('请填写 URL'))
        else cb()
      },
      trigger: 'blur'
    }
  ],
  sms_phones: [
    {
      validator: (_r, _v, cb) => {
        if ((form.type === 'sms' || form.type === 'voice') && !smsPhones.value.trim())
          cb(new Error('请填写接收手机号'))
        else cb()
      },
      trigger: 'blur'
    }
  ]
}

function reset() {
  Object.assign(form, {
    name: '',
    type: 'email',
    enabled: true,
    min_severity: 'warning',
    remark: ''
  })
  Object.assign(email, {
    host: '',
    port: 465,
    username: '',
    password: '',
    from: '',
    use_ssl: true,
    use_tls: false
  })
  emailTo.value = ''
  Object.assign(ding, { webhook: '', secret: '', at_all: false })
  dingAt.value = ''
  Object.assign(wecom, { webhook: '', mentioned_all: false })
  wecomAt.value = ''
  Object.assign(feishu, { webhook: '', secret: '' })
  Object.assign(webhook, { url: '', method: 'POST' })
  webhookHeaders.value = ''
  Object.assign(sms, {
    url: '',
    method: 'POST',
    content_type: 'application/json',
    body_tpl: ''
  })
  smsPhones.value = ''
  smsHeaders.value = ''
}

function onOpen() {
  if (props.editing) {
    const e = props.editing
    Object.assign(form, {
      name: e.name,
      type: e.type,
      enabled: e.enabled,
      min_severity: e.min_severity,
      remark: e.remark
    })
    try {
      const cfg = JSON.parse(e.config || '{}')
      if (e.type === 'email') {
        Object.assign(email, {
          host: cfg.host || '',
          port: cfg.port || 465,
          username: cfg.username || '',
          password: cfg.password || '',
          from: cfg.from || '',
          use_ssl: !!cfg.use_ssl,
          use_tls: !!cfg.use_tls
        })
        emailTo.value = Array.isArray(cfg.to) ? cfg.to.join(', ') : cfg.to || ''
      } else if (e.type === 'dingtalk') {
        Object.assign(ding, {
          webhook: cfg.webhook || '',
          secret: cfg.secret || '',
          at_all: !!cfg.at_all
        })
        dingAt.value = Array.isArray(cfg.at_mobiles) ? cfg.at_mobiles.join(',') : ''
      } else if (e.type === 'wecom') {
        Object.assign(wecom, {
          webhook: cfg.webhook || '',
          mentioned_all: !!cfg.mentioned_all
        })
        wecomAt.value = Array.isArray(cfg.mentioned_mobile)
          ? cfg.mentioned_mobile.join(',')
          : ''
      } else if (e.type === 'feishu') {
        Object.assign(feishu, {
          webhook: cfg.webhook || '',
          secret: cfg.secret || ''
        })
      } else if (e.type === 'webhook') {
        Object.assign(webhook, {
          url: cfg.url || '',
          method: cfg.method || 'POST'
        })
        if (cfg.headers && typeof cfg.headers === 'object') {
          webhookHeaders.value = Object.entries(cfg.headers)
            .map(([k, v]) => `${k}: ${v}`)
            .join('\n')
        }
      } else if (e.type === 'sms' || e.type === 'voice') {
        Object.assign(sms, {
          url: cfg.url || '',
          method: cfg.method || 'POST',
          content_type: cfg.content_type || 'application/json',
          body_tpl: cfg.body_tpl || ''
        })
        smsPhones.value = Array.isArray(cfg.phones) ? cfg.phones.join(', ') : ''
        if (cfg.headers && typeof cfg.headers === 'object') {
          smsHeaders.value = Object.entries(cfg.headers)
            .map(([k, v]) => `${k}: ${v}`)
            .join('\n')
        }
      }
    } catch {
      /* ignore */
    }
  } else {
    reset()
  }
}

watch(
  () => props.modelValue,
  (v) => {
    if (v) onOpen()
  }
)

function buildConfig(): string {
  if (form.type === 'email') {
    const to = emailTo.value
      .split(/[\n,，;；]/)
      .map((s) => s.trim())
      .filter((s) => s)
    return JSON.stringify({ ...email, to })
  }
  if (form.type === 'dingtalk') {
    const at_mobiles = dingAt.value
      .split(/[,，;；]/)
      .map((s) => s.trim())
      .filter((s) => s)
    return JSON.stringify({ ...ding, at_mobiles })
  }
  if (form.type === 'wecom') {
    const mentioned_mobile = wecomAt.value
      .split(/[,，;；]/)
      .map((s) => s.trim())
      .filter((s) => s)
    return JSON.stringify({ ...wecom, mentioned_mobile })
  }
  if (form.type === 'feishu') {
    return JSON.stringify({ ...feishu })
  }
  if (form.type === 'webhook') {
    const headers: Record<string, string> = {}
    webhookHeaders.value
      .split(/\r?\n/)
      .map((l) => l.trim())
      .filter(Boolean)
      .forEach((line) => {
        const idx = line.indexOf(':')
        if (idx > 0) {
          headers[line.substring(0, idx).trim()] = line.substring(idx + 1).trim()
        }
      })
    return JSON.stringify({ ...webhook, headers })
  }
  if (form.type === 'sms' || form.type === 'voice') {
    const phones = smsPhones.value
      .split(/[\n,，;；]/)
      .map((s) => s.trim())
      .filter(Boolean)
    const headers: Record<string, string> = {}
    smsHeaders.value
      .split(/\r?\n/)
      .map((l) => l.trim())
      .filter(Boolean)
      .forEach((line) => {
        const idx = line.indexOf(':')
        if (idx > 0) {
          headers[line.substring(0, idx).trim()] = line.substring(idx + 1).trim()
        }
      })
    return JSON.stringify({ ...sms, phones, headers })
  }
  return '{}'
}

async function onSubmit() {
  if (!formRef.value) return
  const ok = await formRef.value.validate().catch(() => false)
  if (!ok) return
  submitting.value = true
  try {
    const cfg = buildConfig()
    if (props.editing) {
      await updateChannel(props.editing.id, {
        name: form.name,
        enabled: form.enabled,
        min_severity: form.min_severity,
        config: cfg,
        remark: form.remark
      })
      ElMessage.success('已保存')
    } else {
      await createChannel({
        name: form.name,
        type: form.type,
        enabled: form.enabled,
        min_severity: form.min_severity,
        config: cfg,
        remark: form.remark
      })
      ElMessage.success('创建成功')
    }
    emit('saved')
  } finally {
    submitting.value = false
  }
}
</script>
