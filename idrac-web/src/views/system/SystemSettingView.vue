<template>
  <div class="setting-wrap">
    <el-card v-loading="loading" class="setting-card">
      <template #header>
        <div class="card-header">
          <div class="title">
            <el-icon><Timer /></el-icon>
            <span>采集任务</span>
          </div>
          <span class="hint">控制后台内嵌的「自动采集」任务执行频率</span>
        </div>
      </template>

      <el-form label-width="160px" class="form" @submit.prevent>
        <el-form-item label="自动采集间隔">
          <div class="interval-row">
            <el-input-number
              v-model="interval"
              :min="0"
              :max="1440"
              :step="1"
              controls-position="right"
              style="width: 200px"
            />
            <span class="unit">分钟</span>
            <el-tag v-if="interval === 0" type="warning" effect="plain" class="tag">已暂停</el-tag>
            <el-tag v-else type="success" effect="plain" class="tag">每 {{ interval }} 分钟采集一次</el-tag>
          </div>
          <div class="form-tip">
            <p>每隔设置的分钟数遍历所有服务器，调用 BMC 采集硬件配置、温度、功耗、事件日志，并写入时序库。</p>
            <p>建议取值：1 ~ 60。设为 <b>0</b> 可临时暂停内嵌采集（不会重启进程）。</p>
            <p>修改后立即生效，无需重启服务。</p>
          </div>
        </el-form-item>

        <el-form-item label="预设方案">
          <el-radio-group v-model="preset" @change="onPreset">
            <el-radio-button :value="1">高频（1 分钟）</el-radio-button>
            <el-radio-button :value="5">常规（5 分钟）</el-radio-button>
            <el-radio-button :value="10">默认（10 分钟）</el-radio-button>
            <el-radio-button :value="30">省流（30 分钟）</el-radio-button>
            <el-radio-button :value="0">暂停</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item>
          <el-button type="primary" :loading="saving" :disabled="!dirty" @click="onSave">
            保存设置
          </el-button>
          <el-button :disabled="!dirty" @click="onReset">放弃修改</el-button>
          <el-button text @click="load">重新加载</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="info-card">
      <template #header>
        <div class="title">
          <el-icon><InfoFilled /></el-icon>
          <span>说明</span>
        </div>
      </template>
      <ul class="info-list">
        <li>采集任务在主进程内运行，启动后 5 秒先跑一次首采。</li>
        <li>单台机器的单次采集最长 60 秒，超时会被跳过，不会阻塞下一台。</li>
        <li>采集失败不影响后续机器，可在「资产管理」中查看每台的「最近采集时间」。</li>
        <li>若部署了独立的 scheduler 进程，此处仅影响主进程的内嵌采集。</li>
      </ul>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Timer, InfoFilled } from '@element-plus/icons-vue'
import { getCollect, updateCollect } from '@/api/setting'

const loading = ref(false)
const saving = ref(false)
const interval = ref(10)
const original = ref(10)
const preset = ref<number | ''>('')

const dirty = computed(() => interval.value !== original.value)

async function load() {
  loading.value = true
  try {
    const res = await getCollect()
    interval.value = res.collect_interval_minutes ?? 0
    original.value = interval.value
    matchPreset()
  } catch (e: any) {
    ElMessage.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

function matchPreset() {
  if ([0, 1, 5, 10, 30].includes(interval.value)) {
    preset.value = interval.value
  } else {
    preset.value = ''
  }
}

function onPreset(v: number | string | boolean | undefined) {
  const n = Number(v)
  if (!Number.isNaN(n)) interval.value = n
}

function onReset() {
  interval.value = original.value
  matchPreset()
}

async function onSave() {
  saving.value = true
  try {
    const res = await updateCollect(interval.value)
    original.value = res.collect_interval_minutes
    interval.value = res.collect_interval_minutes
    matchPreset()
    ElMessage.success(
      interval.value === 0 ? '已暂停内嵌采集' : `已设为每 ${interval.value} 分钟采集一次`
    )
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.setting-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.setting-card {
  :deep(.el-card__header) {
    padding: 16px 20px;
  }
  .card-header {
    display: flex;
    align-items: center;
    gap: 14px;
    .title {
      display: flex;
      align-items: center;
      gap: 8px;
      font-size: 16px;
      font-weight: 600;
    }
    .hint {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }
  }
  .form {
    padding-top: 8px;
  }
  .interval-row {
    display: flex;
    align-items: center;
    gap: 10px;
    .unit {
      color: var(--el-text-color-regular);
    }
    .tag {
      margin-left: 4px;
    }
  }
  .form-tip {
    margin-top: 8px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.7;
    p {
      margin: 0;
    }
  }
}

.info-card {
  .title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 15px;
    font-weight: 600;
  }
  .info-list {
    margin: 0;
    padding-left: 20px;
    color: var(--el-text-color-regular);
    line-height: 1.9;
    font-size: 13px;
  }
}
</style>
