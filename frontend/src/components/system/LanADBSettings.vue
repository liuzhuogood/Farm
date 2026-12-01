<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Switch } from '@/components/ui/switch'
import { Button } from '@/components/ui/button'

const enabled = ref(false)
const port = ref(5555)
const loading = ref(true)
const saving = ref(false)
const error = ref('')
let request: AbortController | undefined
let disposed = false

async function load() {
  request?.abort()
  const controller = new AbortController()
  request = controller
  loading.value = true
  saving.value = false
  error.value = ''
  try {
    const response = await fetch('/api/adb/lan', { signal: controller.signal })
    if (!response.ok) throw new Error((await response.text()).trim() || '读取局域网 ADB 设置失败')
    const config: { enabled: boolean, port: number } = await response.json()
    if (typeof config.enabled !== 'boolean' || typeof config.port !== 'number') throw new Error('局域网 ADB 设置数据无效')
    if (!disposed && request === controller) {
      enabled.value = config.enabled
      port.value = config.port
    }
  }
  catch (cause) {
    if (!disposed && request === controller) error.value = cause instanceof Error ? cause.message : '读取局域网 ADB 设置失败'
  }
  finally {
    if (!disposed && request === controller) {
      loading.value = false
      request = undefined
    }
  }
}

async function update(value: boolean) {
  if (saving.value || disposed) return
  request?.abort()
  const controller = new AbortController()
  request = controller
  saving.value = true
  error.value = ''
  try {
    const response = await fetch('/api/adb/lan', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled: value }),
      signal: controller.signal,
    })
    if (!response.ok) throw new Error((await response.text()).trim() || '保存局域网 ADB 设置失败')
    const config: { enabled: boolean, port: number } = await response.json()
    if (typeof config.enabled !== 'boolean' || typeof config.port !== 'number') throw new Error('局域网 ADB 设置数据无效')
    if (!disposed && request === controller) {
      enabled.value = config.enabled
      port.value = config.port
    }
  }
  catch (cause) {
    if (!disposed && request === controller) error.value = cause instanceof Error ? cause.message : '保存局域网 ADB 设置失败'
  }
  finally {
    if (!disposed && request === controller) {
      saving.value = false
      request = undefined
    }
  }
}

onMounted(() => { void load() })
onUnmounted(() => { disposed = true; request?.abort() })
</script>

<template>
  <div class="space-y-3 rounded-lg border p-4">
    <div class="flex items-center justify-between gap-4">
      <div>
        <p id="lan-adb-label" class="text-sm font-medium">局域网 ADB 转换</p>
        <p id="lan-adb-description" class="text-xs text-muted-foreground">
          USB 设备接入后自动执行 adb tcpip {{ port }}
        </p>
      </div>
      <Switch
        id="lan-adb"
        :model-value="enabled"
        :disabled="loading || saving"
        aria-label="局域网 ADB 转换开关"
        @update:model-value="value => update(value === true)"
      />
    </div>
    <div v-if="error" class="flex items-center justify-between gap-3" role="alert">
      <p class="text-xs text-destructive">{{ error }}</p>
      <Button variant="outline" size="sm" @click="load">重新加载</Button>
    </div>
  </div>
</template>
