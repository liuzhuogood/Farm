<script setup lang="ts">
import {
  GalleryHorizontal,
  ArrowLeft,
  Camera,
  Circle,
  Crop,
  Ellipsis,
  FolderOpen,
  Home,
  LayoutTemplate,
  ListChecks,
  Loader2,
  Maximize,
  Minimize,
  MonitorOff,
  PictureInPicture2,
  Play,
  Power,
  RotateCw,
  Scaling,
  ScanSearch,
  Settings,
  Square,
  TriangleAlert,
  Terminal,
  Undo2,
  X,
  Activity,
  ChevronDown,
} from 'lucide-vue-next'
import { computed, onMounted, onUnmounted, ref, useId, watch } from 'vue'
import { invoke, isTauri } from '@tauri-apps/api/core'
import { getCurrentWindow } from '@tauri-apps/api/window'
import { toast } from 'vue-sonner'
import { useElementSize } from '@vueuse/core'
import { RouterLink, useRouter } from 'vue-router'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import CopyValueButton from '@/components/common/CopyValueButton.vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Slider } from '@/components/ui/slider'
import { inspectionMode, setInspector } from '@/inspector/guard'
import CaptureLayer from '@/capture/CaptureLayer.vue'
import InspectorPanel from '@/inspector/InspectorPanel.vue'
import { provideInspector } from '@/inspector/useInspector'
import { recordOp } from '@/inspector/opLog'
import RecordingPanel from '@/replay/RecordingPanel.vue'
import ReplayPanel from '@/replay/ReplayPanel.vue'
import ScreenshotsPanel from '@/replay/ScreenshotsPanel.vue'
import { useRecordings } from '@/replay/useRecordings'
import { useReplay } from '@/replay/useReplay'
import { usePlayer } from '@/scrcpy/usePlayer'
import TouchVisualizer from '@/scrcpy/TouchVisualizer.vue'
import AdbShellPanel from '@/scrcpy/AdbShellPanel.vue'
import SplitLayout from '@/components/layout/SplitLayout.vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import FilesView from '@/views/FilesView.vue'
import PlayerSettingsPanel from '@/components/player/PlayerSettingsPanel.vue'
import PlayerMoreMenu from '@/components/player/PlayerMoreMenu.vue'
import ConnectionInfoPanel from '@/components/player/ConnectionInfoPanel.vue'
import VirtualNavBar from '@/components/player/VirtualNavBar.vue'
import DeviceTasksPanel from '@/components/player/DeviceTasksPanel.vue'
import AudioControl from '@/components/player/AudioControl.vue'
import { usePlayerWindows } from '@/composables/usePlayerWindows'
import { connectionModeLabel } from '@/scrcpy/connection'
import { usePlayerSettings } from '@/composables/usePlayerSettings'
import { useIsMobile } from '@/composables/useIsMobile'
import { useFloatingPlayers } from '@/composables/useFloatingPlayers'
import TemplatePanel from '@/template/TemplatePanel.vue'
import { useTemplateMatches } from '@/template/useTemplateMatches'
import { useDesktopConfig } from '@/composables/useDesktopConfig'
import DeviceFileDropOverlay from '@/components/player/DeviceFileDropOverlay.vue'
import AppInstallDialog from '@/components/player/AppInstallDialog.vue'
import SaveToDownloadsDialog from '@/components/player/SaveToDownloadsDialog.vue'
import { useDeviceFileDrop } from '@/composables/useDeviceFileDrop'
import type { RecordingEntry } from '@/api/recordings'

const props = withDefaults(defineProps<{ serial: string, embedded?: boolean }>(), { embedded: false })
const emit = defineEmits<{
  close: []
  layout: [layout: { width: number, height: number, side: 'capture' | 'tools' | null }]
}>()
const serial = computed(() => props.serial)
const router = useRouter()
const drop = useDeviceFileDrop()
const windowEffects = usePlayerWindows(serial)
const playerSettings = usePlayerSettings()
const { open: openFloatingPlayer } = useFloatingPlayers()
const nativePlayerWindow = isTauri() && getCurrentWindow().label.startsWith('player-')
const virtualNavVisible = playerSettings.isVirtualNavVisible(serial)

async function handleCloseSmallWindow() {
  if (isTauri()) {
    try {
      await invoke('close_window')
      return
    }
    catch (e) {
      console.warn('[Desktop] invoke close_window 失败，尝试 window.close()', e)
    }
    try {
      await getCurrentWindow().close()
      return
    }
    catch (e) {
      console.warn('[Desktop] 关闭桌面小窗失败', e)
    }
  }
  emit('close')
}
const desktopConfig = useDesktopConfig()
const isGui = computed(() => {
  return desktopConfig.isDesktop.value || Boolean(
    (window as any).__FARM_DESKTOP_TOKEN__ ||
    (window as any).__TAURI_INTERNALS__ ||
    (window as any).__TAURI__
  )
})
const captureHostId = `capture-actions-${useId()}`

const p = usePlayer(serial.value, {
  embedded: props.embedded,
  onOp: (type, data) => {
    recordOp(serial.value, type, data)
  },
  onTouch: event => touchVisualizerRef.value?.handle(event),
  onFrame: () => ins.ocr.frameChanged(),
  onDisconnect: () => {
    ins.ocr.invalidate()
    if (props.embedded && nativePlayerWindow)
      void windowEffects.restore()
  },
})
const showPip = computed(() => !isGui.value && p.pipSupported.value)
const ins = provideInspector(serial.value, () => p.canvasRef.value, p.frameVersion, () => p.live.value && p.frameVersion() > 0)
const inspectorVisible = ref(false)
const templateOpen = ref(false)
const tm = useTemplateMatches(serial.value, () => p.canvasRef.value)

// 录制 / 重放共享控制器
const replay = useReplay(serial.value, msg => p.switchStream(msg))
const rec = useRecordings(serial.value, () => replay.replaying.value)
const replayOpen = ref(false)
const captureOpen = ref(false)
const shellOpen = ref(false)
const filesOpen = ref(false)
const settingsOpen = ref(false)
// 手机端默认不展开右侧（底部）任务面板，先保证投屏画面可见；桌面端保持默认展开。
const isMobile = useIsMobile()
const taskPanelOpen = ref(!props.embedded && !isMobile.value)
const sizeOpen = ref(false)
const connectionExpanded = ref(false)
const mobileTool = ref<'recording' | 'screenshots' | null>(null)
const touchVisible = ref(localStorage.getItem('show-touch-overlay') !== 'false')
const touchVisualizerRef = ref<InstanceType<typeof TouchVisualizer> | null>(null)
const deleteRecordingTarget = ref<RecordingEntry | null>(null)
const { width: stageWidth } = useElementSize(p.stageRef)
const compactToolbar = computed(() => stageWidth.value < 1280)
const existingToolOpen = computed(() => filesOpen.value || shellOpen.value || inspectorVisible.value || replayOpen.value || templateOpen.value || settingsOpen.value)
const tasksVisible = computed(() => taskPanelOpen.value && !captureOpen.value && !existingToolOpen.value)
const sidePanel = computed(() => captureOpen.value ? 'capture' : existingToolOpen.value || taskPanelOpen.value ? 'tools' : null)

const localToolbarVisible = ref(true)
const isNativeToolbarHovered = ref(false)
const isWindowEffectsActive = ref(false)
const isMoreMenuOpen = ref(false)
const isAudioOpen = ref(false)
let nativeToolbarTimer: ReturnType<typeof setTimeout> | undefined

const isNativeToolbarActive = computed(() => isNativeToolbarHovered.value || isWindowEffectsActive.value || isMoreMenuOpen.value || isAudioOpen.value)
const toolbarVisible = computed(() => nativePlayerWindow ? isNativeToolbarActive.value : props.embedded ? isNativeToolbarActive.value : localToolbarVisible.value)
const isAlwaysOnTop = ref(false)

function onToolbarEnter() {
  if (nativeToolbarTimer) {
    clearTimeout(nativeToolbarTimer)
    nativeToolbarTimer = undefined
  }
  isNativeToolbarHovered.value = true
}

function onToolbarLeave() {
  if (nativeToolbarTimer) {
    clearTimeout(nativeToolbarTimer)
  }
  nativeToolbarTimer = setTimeout(() => {
    nativeToolbarTimer = undefined
    // Revealing replaces the handle under the pointer before mouseenter may fire.
    isNativeToolbarHovered.value = Boolean(p.stageRef.value?.querySelector('[data-player-toolbar]:hover'))
  }, 400)
}

function revealToolbar() {
  onToolbarEnter()
  // The handle is replaced on reveal; hide again if the pointer has already left
  // rather than relying on a mouseleave event from the removed handle.
  onToolbarLeave()
}

// 顶部把手只在指针靠近窗口顶部时出现，避免常驻遮挡画面。
const TOP_HANDLE_HOT_ZONE = 24
const showTopHandle = ref(false)

function onStagePointer(event: PointerEvent) {
  const host = event.currentTarget as HTMLElement | null
  if (!host)
    return
  const rect = host.getBoundingClientRect()
  showTopHandle.value = event.clientY - rect.top <= TOP_HANDLE_HOT_ZONE
}

function hideTopHandle() {
  showTopHandle.value = false
}

// 从设备详情页打开投屏小窗：桌面端使用原生窗口，Web 端使用共享的内嵌浮窗。
async function openSmallWindow() {
  if (isTauri()) {
    try {
      const size = playerSettings.floatingSize.value
      const targetW = size === 'compact' ? 320 : size === 'large' ? 440 : 380
      const baseH = size === 'compact' ? 680 : size === 'large' ? 880 : 780
      await invoke('open_device_window', { serial: serial.value, width: targetW, height: baseH })
      return
    }
    catch (error) {
      console.warn('[Desktop] 打开原生投屏小窗失败', error)
      toast.error('打开投屏小窗失败，请稍后重试')
      return
    }
  }
  openFloatingPlayer(serial.value)
}

async function dragBorderlessWindow(event: MouseEvent) {
  if (!nativePlayerWindow || !windowEffects.player.value?.borderless || event.button !== 0) return
  if ((event.target as HTMLElement).closest('button, a, input, [role="slider"]')) return
  try {
    await getCurrentWindow().startDragging()
  }
  catch (error) {
    console.warn('[Desktop] 拖动无边框小窗失败', error)
  }
}

async function initAlwaysOnTop() {
  if (isGui.value && isTauri()) {
    try {
      isAlwaysOnTop.value = await invoke<boolean>('is_window_always_on_top')
    }
    catch (e) {
      console.warn('获取置顶状态失败', e)
    }
  }
}

async function toggleAlwaysOnTop() {
  if (isGui.value && isTauri()) {
    try {
      const next = !isAlwaysOnTop.value
      await invoke('set_window_always_on_top', { alwaysOnTop: next })
      isAlwaysOnTop.value = next
    }
    catch (e) {
      console.warn('切换置顶状态失败', e)
    }
  }
}

watch(toolbarVisible, visible => {
  if (!visible && !props.embedded) {
    toast.info('顶栏已隐藏', {
      description: '点击窗口顶部把手可重新显示。',
      duration: 5000,
    })
  }
})

watch([p.videoSize, sidePanel], ([size, side]) => {
  emit('layout', { width: size.w, height: size.h, side })
}, { immediate: true })

onMounted(() => {
  if (serial.value) {
    tm.start()
    void rec.loadHistory()
  }
  if (props.embedded && isGui.value) {
    void initAlwaysOnTop()
  }
})

onUnmounted(() => {
  if (nativeToolbarTimer) {
    clearTimeout(nativeToolbarTimer)
    nativeToolbarTimer = undefined
  }
  if (inspectorVisible.value)
    setInspector(false)
})

function closeSidePanels() {
  filesOpen.value = false
  shellOpen.value = false
  if (inspectorVisible.value) {
    inspectorVisible.value = false
    setInspector(false)
    ins.closeInspector()
  }
  if (replayOpen.value) {
    replayOpen.value = false
    replay.panelOpen.value = false
  }
  templateOpen.value = false
  settingsOpen.value = false
}

function toggleTasks() {
  if (tasksVisible.value) {
    taskPanelOpen.value = false
    return
  }
  closeSidePanels()
  captureOpen.value = false
  taskPanelOpen.value = true
}

function openReplayPanel() {
  closeSidePanels()
  replayOpen.value = true
  replay.panelOpen.value = true
  void replay.restore()
  void replay.loadList()
}

function toggleReplayPanel() {
  if (replayOpen.value) {
    replayOpen.value = false
    replay.panelOpen.value = false
  }
  else {
    openReplayPanel()
  }
}

async function startReplayFromRecording(entry: RecordingEntry) {
  openReplayPanel()
  await replay.start(entry.recording_id, entry)
}

async function confirmDeleteRecording() {
  if (!deleteRecordingTarget.value)
    return
  try {
    await rec.remove(deleteRecordingTarget.value.recording_id)
    await replay.loadList()
  }
  catch {
    // 错误由面板消息呈现
  }
  finally {
    deleteRecordingTarget.value = null
  }
}

function toggleInspector() {
  if (inspectorVisible.value) {
    inspectorVisible.value = false
    setInspector(false)
    ins.closeInspector()
    return
  }
  closeSidePanels()
  inspectorVisible.value = true
  setInspector(true, ins.ocr.running.value ? 'ocr' : 'color')
}

function openShell() {
  if (shellOpen.value) {
    shellOpen.value = false
    return
  }
  closeSidePanels()
  shellOpen.value = true
}

function openFiles() {
  if (filesOpen.value) {
    filesOpen.value = false
    return
  }
  closeSidePanels()
  filesOpen.value = true
}

function openTemplate() {
  if (templateOpen.value) {
    templateOpen.value = false
    return
  }
  closeSidePanels()
  templateOpen.value = true
}

function setTouchVisible(on: boolean) {
  touchVisible.value = on
  localStorage.setItem('show-touch-overlay', String(on))
}

function openSettings() {
  if (settingsOpen.value) {
    settingsOpen.value = false
    return
  }
  closeSidePanels()
  settingsOpen.value = true
}

// 从小窗进入设备详情（完整投屏详情页）
async function openDeviceDetail() {
  if (nativePlayerWindow) {
    try {
      // 设备详情统一在主窗口打开，独立小窗随关闭，不再把详情塞进小窗。
      await invoke('open_main_device_detail', { serial: props.serial })
      await invoke('close_window')
      return
    }
    catch (e) {
      console.warn('[Desktop] 唤起主窗口详情失败，在当前窗口打开', e)
    }
  }
  router.push({ name: 'player', query: { serial: props.serial } })
  // Web 内嵌浮窗与主页面共用同一实例，进入详情后关闭浮窗。
  if (props.embedded)
    emit('close')
}

const scaleModel = computed({
  get: () => [p.displayScale.value ?? 100],
  set: (v: number[]) => p.setDisplayScale(v[0]),
})

async function onReboot() {
  try {
    await p.reboot()
  }
  catch (e) {
    p.statusText.value = e instanceof Error ? e.message : '重启请求失败'
  }
}

function handleEscape(event: KeyboardEvent) {
  if (captureOpen.value) {
    event.preventDefault()
    captureOpen.value = false
  }
}

defineExpose({ handleEscape })
</script>

<template>
  <div v-if="!serial" class="flex h-full items-center justify-center">
    <Empty>
      <EmptyHeader>
        <EmptyMedia variant="icon"><TriangleAlert /></EmptyMedia>
        <EmptyTitle>缺少设备 serial</EmptyTitle>
        <EmptyDescription>请从首页设备列表进入投屏。</EmptyDescription>
      </EmptyHeader>
      <Button as-child><RouterLink to="/">返回首页</RouterLink></Button>
    </Empty>
  </div>

  <div v-else :ref="p.stageRef" class="relative flex min-h-0 min-w-0 flex-col" :class="embedded ? 'h-full overflow-hidden bg-black' : 'h-full bg-slate-100/90 text-slate-900 dark:bg-[#060810] dark:text-white transition-colors duration-200'" @pointermove="onStagePointer" @pointerdown="onStagePointer" @pointerleave="hideTopHandle">
    <!-- 工具栏隐藏时的顶部唤出把手：指针靠近顶部才显示 -->
    <div
      v-if="!toolbarVisible && showTopHandle"
      class="pointer-events-none absolute top-0 inset-x-0 z-50 flex items-start justify-center"
    >
      <button
        type="button"
        class="pointer-events-auto flex h-4 items-center justify-center gap-1.5 rounded-b bg-muted/80 px-4 text-muted-foreground shadow-sm backdrop-blur transition-all hover:h-5 hover:bg-muted hover:text-foreground cursor-pointer opacity-60 hover:opacity-100"
        aria-label="展开工具条"
        title="悬停或点击展开工具条"
        @mouseenter="revealToolbar"
        @mouseleave="onToolbarLeave"
        @click="revealToolbar"
      >
        <span aria-hidden="true" class="h-1.5 w-1.5 rounded-full" :class="p.live.value ? 'bg-emerald-500' : 'bg-slate-400'" />
        <ChevronDown class="h-3 w-3" />
      </button>
    </div>

    <!-- 工具栏复用 AppHeader 公共组件 -->
    <AppHeader
      v-if="toolbarVisible"
      data-player-toolbar
      :embedded="embedded"
      :compact-toolbar="compactToolbar"
      :show-nav="false"
      :show-config="false"
      :window-inset="false"
      :class="[
        embedded ? 'absolute top-0 inset-x-0 z-40' : '',
      ]"
      @mouseenter="onToolbarEnter"
      @mouseleave="onToolbarLeave"
      @mousedown="dragBorderlessWindow"
    >
      <template #left>
        <div class="flex min-w-0 items-center gap-1.5 sm:gap-2">
          <Button
            v-if="embedded"
            variant="ghost"
            size="icon"
            aria-label="关闭小窗"
            title="关闭小窗"
            class="h-8 w-8 rounded-xl text-slate-600 hover:text-red-600 hover:bg-red-500/10 dark:text-slate-300 dark:hover:text-red-400 dark:hover:bg-red-500/15 cursor-pointer transition-colors"
            @click.stop="handleCloseSmallWindow"
          >
            <X class="h-4 w-4" />
          </Button>
          <Button
            v-else
            variant="ghost"
            size="icon"
            aria-label="返回设备列表"
            as-child
            class="h-8 w-8 rounded-xl border border-slate-200/70 bg-white/70 text-slate-700 hover:bg-slate-200/80 hover:text-slate-950 dark:border-white/10 dark:bg-white/5 dark:text-slate-200 dark:hover:bg-white/15 dark:hover:text-white cursor-pointer transition-colors"
          >
            <RouterLink to="/"><ArrowLeft class="h-4 w-4" /></RouterLink>
          </Button>
          <span
            class="ml-1 min-w-0 max-w-44 truncate font-mono text-xs font-bold tracking-tight text-slate-900 dark:text-white"
            :class="{ 'cursor-move select-none': embedded }"
            :title="serial"
          >
            {{ serial }}
          </span>
          <CopyValueButton :value="serial" label="设备地址" />
          <span
            v-if="!embedded"
            class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold backdrop-blur-md"
            :class="p.live.value ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-500/30' : 'bg-slate-200/70 text-slate-600 border border-slate-300/60 dark:bg-white/5 dark:text-slate-400 dark:border-white/10'"
          >
            <span class="h-1.5 w-1.5 rounded-full" :class="p.live.value ? 'bg-emerald-500 dark:bg-emerald-400 animate-pulse' : 'bg-slate-400'" />
            {{ p.statusText.value }}
          </span>
          <Badge
            v-if="!embedded && p.showFps.value"
            class="toolbar-secondary rounded-lg font-mono text-[10px] border border-slate-200/80 bg-white/60 dark:border-white/10 dark:bg-white/5 text-slate-600 dark:text-slate-300"
            variant="outline"
          >
            {{ p.fps.value }} fps
          </Badge>
          <Badge
            v-if="!embedded && p.live.value"
            class="toolbar-secondary rounded-lg text-[10px] border border-slate-200/80 bg-white/60 dark:border-white/10 dark:bg-white/5"
            :class="p.connection.value.mode === 'forward' ? 'text-slate-600 dark:text-slate-300' : 'text-emerald-700 dark:text-emerald-300'"
            variant="outline"
            :title="`媒体传输：${p.connection.value.mode === 'forward' ? '经服务端 TCP 转发' : p.connection.value.mode === 'relay' ? '经 TURN 中继' : '服务端 UDP 直连'}`"
          >
            {{ connectionModeLabel[p.connection.value.mode] }}
          </Badge>
        </div>
      </template>

      <template #actions>
        <!-- 小窗默认仅保留三大导航键，其余操作收入更多。 -->
        <div v-if="embedded" class="flex shrink-0 items-center gap-0.5">
          <Button variant="ghost" size="icon" title="切换任务" aria-label="切换任务" @click="p.pressRecents()">
            <GalleryHorizontal class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="主页" aria-label="主页" @click="p.pressHome()">
            <Circle class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" title="返回" aria-label="返回" @click="p.pressBack()">
            <Undo2 class="h-4 w-4" />
          </Button>
        <PlayerMoreMenu
          :native-player-window="nativePlayerWindow"
          :is-gui="isGui"
          :is-always-on-top="isAlwaysOnTop"
          :show-pip="showPip"
          :pip-supported="p.pipSupported.value"
          :pip-active="p.pipActive.value"
          :power-busy="p.powerBusy.value"
          :fullscreen="p.fullscreen.value"
          :audio-ready="p.audioReady.value"
          :audio-muted="p.audioMuted.value"
          :audio-volume="p.audioVolume.value"
          :audio-title="p.audioTitle.value"
          :opacity="windowEffects.player.value?.opacity ?? 100"
          :click-through="windowEffects.player.value?.clickThrough ?? false"
          :connection="p.connection.value"
          :live="p.live.value"
          :shortcut="windowEffects.shortcut.value"
          :window-busy="windowEffects.busy.value"
          @update:open="isMoreMenuOpen = $event"
          @update:always-on-top="toggleAlwaysOnTop()"
          @update:pip="p.togglePip()"
          @update:audio-open="isAudioOpen = $event"
          @toggle-audio="p.toggleAudio()"
          @set-audio-volume="p.setAudioVolume($event)"
          @set-opacity="windowEffects.setOpacity"
          @set-click-through="windowEffects.setClickThrough"
          @restore="windowEffects.restore"
          @window-effects-active="isWindowEffectsActive = $event"
          @press-power="p.pressPower()"
          @rotate="p.rotate()"
          @toggle-fullscreen="p.toggleFullscreen()"
          @open-device-detail="openDeviceDetail()"
          @toggle-tasks="toggleTasks()"
          @open-settings="openSettings()"
        />
      </div>

      <!-- 完整页面模式工具栏 -->
      <div v-else class="flex shrink-0 items-center gap-1">
        <Button variant="ghost" size="icon" title="切换任务" aria-label="切换任务" @click="p.pressRecents()">
          <GalleryHorizontal class="h-5 w-5" />
        </Button>
        <Button variant="ghost" size="icon" title="主页" aria-label="主页" @click="p.pressHome()">
          <Circle class="h-5 w-5" />
        </Button>
        <Button variant="ghost" size="icon" title="返回" aria-label="返回" @click="p.pressBack()">
          <Undo2 class="h-5 w-5" />
        </Button>
        <span class="mx-0.5 h-5 w-px shrink-0 bg-slate-300/80 dark:bg-white/15" aria-hidden="true" />
        <Button variant="ghost" size="icon" title="打开小窗" aria-label="打开小窗" @click="openSmallWindow()">
          <PictureInPicture2 class="h-5 w-5" />
        </Button>
        <Button variant="ghost" size="icon" title="任务情况" aria-label="任务情况" :aria-pressed="tasksVisible" :class="{ 'bg-accent': tasksVisible }" @click="toggleTasks()"><ListChecks class="h-5 w-5" /></Button>
        <Button class="toolbar-secondary" variant="ghost" size="icon" title="电源键" aria-label="电源键" :disabled="p.powerBusy.value" @click="p.pressPower()">
          <Power class="h-5 w-5" />
        </Button>
        <Button class="toolbar-secondary" variant="ghost" size="icon" title="横竖屏" aria-label="横竖屏" @click="p.rotate()">
          <RotateCw class="h-5 w-5" />
        </Button>
        <AudioControl
          :ready="p.audioReady.value" :muted="p.audioMuted.value"
          :volume="p.audioVolume.value" :title="p.audioTitle.value"
          @toggle="p.toggleAudio()" @volume="p.setAudioVolume($event)"
          @update:open="isAudioOpen = $event"
        />
        <Button class="toolbar-optional" variant="ghost" size="icon" title="文件管理" aria-label="文件管理" @click="openFiles()">
          <FolderOpen class="h-5 w-5" />
        </Button>
        <Button class="toolbar-optional" variant="ghost" size="icon" title="ADB Shell" aria-label="ADB Shell" @click="openShell()">
          <Terminal class="h-5 w-5" />
        </Button>
        <Button
          v-if="rec.running.value"
          variant="ghost" size="icon" title="停止录制" aria-label="停止录制"
          class="toolbar-optional text-destructive" :disabled="rec.busy.value" @click="rec.stop()"
        >
          <Square class="h-5 w-5 fill-current" />
        </Button>
        <Popover v-else>
          <PopoverTrigger as-child>
            <Button class="toolbar-optional" variant="ghost" size="icon" title="录制" aria-label="录制">
              <Circle class="h-5 w-5 fill-current" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-auto p-3">
            <RecordingPanel
              :serial="serial"
              :minutes="rec.minutes.value" :record-audio="rec.recordAudio.value"
              :busy="rec.busy.value" :running="rec.running.value"
              :state-msg="rec.stateMsg.value" :history="rec.history.value" :history-error="rec.historyError.value"
              @update:minutes="rec.minutes.value = $event"
              @update:record-audio="rec.recordAudio.value = $event"
              @start="rec.start(rec.minutes.value, rec.recordAudio.value)"
              @stop="rec.stop()"
              @replay="startReplayFromRecording"
              @delete="deleteRecordingTarget = $event"
            />
          </PopoverContent>
        </Popover>
        <Button class="toolbar-optional"
          variant="ghost" size="icon" title="重放" aria-label="重放"
          :class="{ 'bg-accent': replayOpen || replay.replaying.value }"
          @click="toggleReplayPanel()"
        >
          <Play class="h-5 w-5" />
        </Button>
        <Popover>
          <PopoverTrigger as-child>
            <Button class="toolbar-optional" variant="ghost" size="icon" title="截图" aria-label="截图">
              <Camera class="h-5 w-5" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-auto p-3">
            <ScreenshotsPanel :serial="serial" :get-canvas="() => p.canvasRef.value" />
          </PopoverContent>
        </Popover>
        <Button class="toolbar-optional"
          variant="ghost" size="icon" title="区域截图" aria-label="区域截图"
          :disabled="!p.videoSize.value.w" @click="captureOpen = true"
        >
          <Crop class="h-5 w-5" />
        </Button>
        <Button class="toolbar-optional"
          variant="ghost" size="icon"
          :title="p.fullscreen.value ? '退出全屏' : '全屏'" :aria-label="p.fullscreen.value ? '退出全屏' : '全屏'"
          @click="p.toggleFullscreen()"
        >
          <Minimize v-if="p.fullscreen.value" class="h-5 w-5" />
          <Maximize v-else class="h-5 w-5" />
        </Button>

        <Button
          class="toolbar-secondary"
          variant="ghost" size="icon"
          title="检查画布与界面" aria-label="检查"
          :class="{ 'bg-accent': inspectorVisible }"
          @click="toggleInspector()"
        >
          <ScanSearch class="h-5 w-5" />
        </Button>
        <Button
          class="toolbar-secondary"
          variant="ghost" size="icon"
          title="模板管理" aria-label="模板管理"
          :class="{ 'bg-accent': templateOpen }"
          @click="openTemplate()"
        >
          <LayoutTemplate class="h-5 w-5" />
        </Button>
        <Button class="toolbar-optional" variant="ghost" size="icon" title="设置" aria-label="设置" :class="{ 'bg-accent': settingsOpen }" @click="openSettings()">
          <Settings class="h-5 w-5" />
        </Button>
        <DropdownMenu :modal="false" @update:open="(v: boolean) => { if (!v) connectionExpanded = false }">
          <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon" title="更多" aria-label="更多">
              <Ellipsis class="h-5 w-5" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuLabel v-if="compactToolbar && (p.live.value || p.showFps.value)" class="flex items-center justify-between font-mono text-xs text-muted-foreground">
              <span>{{ p.fps.value }} fps</span>
              <span v-if="p.live.value">{{ connectionModeLabel[p.connection.value.mode] }}</span>
            </DropdownMenuLabel>
            <DropdownMenuItem v-if="compactToolbar" @select="p.pressBack()"><Undo2 class="h-4 w-4" />返回</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" @select="p.pressRecents()"><GalleryHorizontal class="h-4 w-4" />切换任务</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" @select="p.pressHome()"><Home class="h-4 w-4" />主页</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" :disabled="p.powerBusy.value" @select="p.pressPower()"><Power class="h-4 w-4" />电源键</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" @select="p.rotate()"><RotateCw class="h-4 w-4" />横竖屏</DropdownMenuItem>
            <DropdownMenuSeparator v-if="compactToolbar" />
            <DropdownMenuItem v-if="compactToolbar && rec.running.value" :disabled="rec.busy.value" @select="rec.stop()"><Square class="h-4 w-4" />停止录制</DropdownMenuItem>
            <DropdownMenuItem v-else-if="compactToolbar" @select="mobileTool = 'recording'"><Circle class="h-4 w-4" />录制</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" @select="toggleReplayPanel()"><Play class="h-4 w-4" />重放</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" @select="mobileTool = 'screenshots'"><Camera class="h-4 w-4" />截图</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" :disabled="!p.videoSize.value.w" @select="captureOpen = true"><Crop class="h-4 w-4" />区域截图</DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" @select="p.toggleFullscreen()">
              <Minimize v-if="p.fullscreen.value" class="h-4 w-4" /><Maximize v-else class="h-4 w-4" />{{ p.fullscreen.value ? '退出全屏' : '全屏' }}
            </DropdownMenuItem>
            <DropdownMenuItem v-if="compactToolbar" @select="toggleInspector()"><ScanSearch class="h-4 w-4" />检查</DropdownMenuItem>
            <DropdownMenuSeparator v-if="compactToolbar" />
            <DropdownMenuItem @select="openFiles()"><FolderOpen class="h-4 w-4" />文件管理</DropdownMenuItem>
            <DropdownMenuItem @select="openTemplate()"><LayoutTemplate class="h-4 w-4" />模板管理</DropdownMenuItem>
            <DropdownMenuItem @select="openShell()"><Terminal class="h-4 w-4" />ADB Shell</DropdownMenuItem>
            <DropdownMenuItem :disabled="!p.pipSupported.value" @select="p.togglePip()">
              <PictureInPicture2 class="h-4 w-4" />{{ p.pipActive.value ? '退出画中画' : '画中画' }}
            </DropdownMenuItem>
            <DropdownMenuItem @select="sizeOpen = true">
              <Scaling class="h-4 w-4" />显示尺寸
            </DropdownMenuItem>
            <DropdownMenuItem class="justify-between" @select.prevent="connectionExpanded = !connectionExpanded">
              <span class="flex items-center gap-2"><Activity class="h-4 w-4" />连接信息</span>
              <ChevronDown class="h-4 w-4 shrink-0 text-muted-foreground transition-transform" :class="{ 'rotate-180': connectionExpanded }" />
            </DropdownMenuItem>
            <div v-if="connectionExpanded" class="px-2 pb-2" @pointerdown.stop @click.stop>
              <ConnectionInfoPanel :info="p.connection.value" :live="p.live.value" />
            </div>
            <DropdownMenuItem @select="openSettings()"><Settings class="h-4 w-4" />设置</DropdownMenuItem>
            <DropdownMenuSeparator />
            <AlertDialog>
              <AlertDialogTrigger as-child>
                <div
                  class="relative flex cursor-pointer select-none items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-destructive outline-none hover:bg-accent focus:bg-accent"
                  role="menuitem"
                >
                  <Power class="h-4 w-4" />重启设备
                </div>
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>重启这台设备？</AlertDialogTitle>
                  <AlertDialogDescription>
                    <span class="inline-flex items-center gap-1">{{ serial }}<CopyValueButton :value="serial" label="设备地址" /></span> 将立即重启，当前投屏连接会中断并自动重连。
                  </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>取消</AlertDialogCancel>
                  <AlertDialogAction :disabled="p.rebooting.value" @click="onReboot">
                    {{ p.rebooting.value ? '正在重启…' : '确认重启' }}
                  </AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </template>
  </AppHeader>
    <Dialog :open="mobileTool !== null" @update:open="(open) => { if (!open) mobileTool = null }">
      <DialogContent class="max-h-[calc(100dvh-2rem)] grid-cols-1 overflow-y-auto" :aria-describedby="undefined">
        <DialogHeader><DialogTitle>{{ mobileTool === 'recording' ? '录制' : '截图' }}</DialogTitle></DialogHeader>
        <RecordingPanel
          v-if="mobileTool === 'recording'"
          :serial="serial"
          :minutes="rec.minutes.value" :record-audio="rec.recordAudio.value"
          :busy="rec.busy.value" :running="rec.running.value"
          :state-msg="rec.stateMsg.value" :history="rec.history.value" :history-error="rec.historyError.value"
          @update:minutes="rec.minutes.value = $event"
          @update:record-audio="rec.recordAudio.value = $event"
          @start="rec.start(rec.minutes.value, rec.recordAudio.value)"
          @stop="rec.stop()"
          @replay="mobileTool = null; startReplayFromRecording($event)"
          @delete="deleteRecordingTarget = $event"
        />
        <ScreenshotsPanel v-else-if="mobileTool === 'screenshots'" :serial="serial" :get-canvas="() => p.canvasRef.value" />
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="sizeOpen">
      <DialogContent class="w-72">
        <DialogHeader><DialogTitle>显示尺寸</DialogTitle></DialogHeader>
        <Slider v-model="scaleModel" :min="25" :max="175" :step="1" aria-label="显示尺寸百分比" />
        <div class="flex items-center justify-between text-xs text-muted-foreground">
          <span>{{ p.displayLabel.value }}</span><Button variant="ghost" size="sm" @click="p.fitWindow()">适应窗口</Button>
        </div>
      </DialogContent>
    </Dialog>
    <!-- 舞台 + 侧栏 -->
    <SplitLayout :class="{ 'capture-layout': captureOpen, 'task-layout': tasksVisible }" :open="sidePanel !== null">
      <template #main><div class="flex h-full min-h-0 flex-col overflow-hidden p-0" :class="embedded ? 'bg-black' : 'bg-transparent overflow-auto'">
      <main
        data-player-viewport
        class="relative flex min-w-0 flex-1 items-center p-3 sm:p-5"
        :class="embedded ? 'min-h-0 justify-center bg-black !p-0' : 'min-h-0 justify-center py-8 sm:py-10'"
        @dragenter="drop.onDragEnter"
        @dragover="drop.onDragOver"
        @dragleave="drop.onDragLeave"
        @drop="drop.onDrop"
      >
        <!-- 全息星芒网格背景（仅在非小窗详情模式下展现） -->
        <div
          v-if="!embedded"
          class="pointer-events-none absolute inset-0 z-0 overflow-hidden"
        >
          <!-- 极光光斑 1 -->
          <div
            class="absolute -top-32 -left-32 h-[450px] w-[450px] rounded-full blur-[140px] bg-gradient-to-tr from-indigo-500/15 via-purple-500/10 to-transparent dark:from-indigo-600/25 dark:via-purple-600/20"
          />
          <!-- 极光光斑 2 -->
          <div
            class="absolute -bottom-32 -right-32 h-[500px] w-[500px] rounded-full blur-[150px] bg-gradient-to-bl from-cyan-400/15 via-blue-500/10 to-transparent dark:from-cyan-500/25 dark:via-blue-600/20"
          />
          <!-- 网格星点 -->
          <div
            class="absolute inset-0 text-slate-900/10 dark:text-white/15 opacity-70"
            style="background-image: radial-gradient(currentColor 1px, transparent 1px); background-size: 32px 32px;"
          />
        </div>

        <div class="relative z-10 flex flex-col transition-transform">
          <div class="relative">
            <canvas
              :ref="p.canvasRef"
              tabindex="0"
              class="block touch-none bg-black select-none transition-shadow"
              :class="[
                embedded
                  ? ''
                  : 'rounded-2xl shadow-[0_20px_50px_rgba(0,0,0,0.35)] ring-1 ring-slate-300/60 dark:ring-white/10 overflow-hidden',
                inspectorVisible && inspectionMode ? 'cursor-crosshair' : '',
              ]"
              aria-label="设备投屏画面"
              @pointerdown="p.canvasRef.value?.focus({ preventScroll: true })"
            />
            <canvas
              :ref="ins.overlayRef"
              class="pointer-events-none absolute inset-0 h-full w-full"
              aria-hidden="true"
            />
            <canvas
              :ref="tm.overlayRef"
              class="pointer-events-none absolute inset-0 h-full w-full"
              aria-hidden="true"
            />
            <TouchVisualizer ref="touchVisualizerRef" :visible="touchVisible" :width="p.videoSize.value.w" :height="p.videoSize.value.h" />
            <CaptureLayer
              v-if="captureOpen" :serial="serial" :get-canvas="() => p.canvasRef.value"
              :actions-target="`#${captureHostId}`"
              @close="captureOpen = false"
            />

            <!-- 投屏拖拽文件高亮浮层 -->
            <DeviceFileDropOverlay :visible="drop.isDragging.value" :drag-kind="drop.dragKind.value" />

            <!-- 加载中 -->
            <div v-if="p.loading.value" class="absolute inset-0 flex flex-col items-center justify-center gap-3 rounded-sm bg-black/60">
              <Loader2 class="h-8 w-8 animate-spin text-white" />
              <p class="text-sm text-white/80">{{ p.statusText.value }}</p>
            </div>

            <!-- 连接失败 -->
            <div v-if="p.errorMsg.value" class="absolute inset-0 flex items-center justify-center rounded-sm bg-black/70 p-4">
              <div class="flex max-w-sm flex-col items-center gap-2 rounded-xl bg-card p-6 text-center">
                <TriangleAlert class="h-8 w-8 text-destructive" />
                <p class="text-base font-semibold">连接失败</p>
                <p class="text-sm text-muted-foreground">{{ p.errorMsg.value }}</p>
                <Button class="mt-2" @click="p.retry()">重新连接</Button>
              </div>
            </div>
          </div>
          <!-- 虚拟导航键与投屏画面同宽，跟随画面下方；按住空白处可拖动无边框小窗。 -->
          <VirtualNavBar
            v-if="virtualNavVisible"
            class="[&_button]:text-white/85 [&_button:hover]:bg-white/15 [&_button:hover]:text-white"
            @back="p.pressBack()"
            @home="p.pressHome()"
            @recents="p.pressRecents()"
            @drag="dragBorderlessWindow"
          >
            <template #more>
              <PlayerMoreMenu
                :native-player-window="nativePlayerWindow"
                :is-gui="isGui"
                :is-always-on-top="isAlwaysOnTop"
                :show-pip="showPip"
                :pip-supported="p.pipSupported.value"
                :pip-active="p.pipActive.value"
                :power-busy="p.powerBusy.value"
                :fullscreen="p.fullscreen.value"
                :audio-ready="p.audioReady.value"
                :audio-muted="p.audioMuted.value"
                :audio-volume="p.audioVolume.value"
                :audio-title="p.audioTitle.value"
                :opacity="windowEffects.player.value?.opacity ?? 100"
                :click-through="windowEffects.player.value?.clickThrough ?? false"
                :connection="p.connection.value"
                :live="p.live.value"
                :shortcut="windowEffects.shortcut.value"
                :window-busy="windowEffects.busy.value"
                @update:open="isMoreMenuOpen = $event"
                @update:always-on-top="toggleAlwaysOnTop()"
                @update:pip="p.togglePip()"
                @update:audio-open="isAudioOpen = $event"
                @toggle-audio="p.toggleAudio()"
                @set-audio-volume="p.setAudioVolume($event)"
                @set-opacity="windowEffects.setOpacity"
                @set-click-through="windowEffects.setClickThrough"
                @restore="windowEffects.restore"
                @window-effects-active="isWindowEffectsActive = $event"
                @press-power="p.pressPower()"
                @rotate="p.rotate()"
                @toggle-fullscreen="p.toggleFullscreen()"
                @open-device-detail="openDeviceDetail()"
                @toggle-tasks="toggleTasks()"
                @open-settings="openSettings()"
              />
            </template>
          </VirtualNavBar>
        </div>
        <!-- 灭屏提示 -->
        <div v-if="p.screenOff.value" class="absolute inset-x-0 top-0 flex justify-center p-3">
          <Badge variant="secondary" class="gap-1.5 px-3 py-1.5">
            <MonitorOff class="h-4 w-4" />设备屏幕已熄灭（双击画面可点亮）
          </Badge>
        </div>

        <!-- 重放中徽标 -->
        <div v-if="replay.replaying.value" class="absolute inset-x-0 top-0 flex justify-center p-3">
          <Badge class="gap-1.5 px-3 py-1.5">正在重放{{ replay.loop.value ? '（循环）' : '' }}</Badge>
        </div>
      </main>
      </div></template>
      <template #side>
      <div v-if="captureOpen" :id="captureHostId" class="h-full overflow-auto bg-card" />
      <div v-show="!captureOpen" class="flex h-full min-h-0 flex-col">
      <DeviceTasksPanel v-if="taskPanelOpen" v-show="tasksVisible" :serial="serial" :active="tasksVisible" @close="taskPanelOpen = false" />
      <FilesView v-if="filesOpen" :serial="serial" embedded @close="filesOpen = false" />
      <InspectorPanel v-else-if="inspectorVisible" @close="inspectorVisible = false; setInspector(false)" />
      <AdbShellPanel v-else-if="shellOpen" :serial="serial" @close="shellOpen = false" />
      <ReplayPanel v-else-if="replayOpen"
        :serial="serial"
        :replaying="replay.replaying.value"
        :current-id="replay.currentId.value"
        :current-name="replay.currentEntry.value ? replay.currentEntry.value.recording_id : ''"
        :elapsed="replay.elapsedMs.value" :total="replay.totalMs.value" :remain="replay.remainMs.value"
        :loop-checked="replay.loop.value" :paused="replay.paused.value"
        :segment-on="replay.segmentOn.value" :segment-len="replay.segmentLenMs.value"
        :msg="replay.msg.value" :list="replay.list.value" :list-error="replay.listError.value"
        @close="toggleReplayPanel()"
        @stop="replay.stop()"
        @pause="replay.togglePause()"
        @loop="replay.loop.value = $event"
        @seek="replay.seek($event)"
        @seek-preview="replay.previewSeek($event); replay.setDragging($event !== null)"
        @seg-toggle="replay.toggleSegment($event)"
        @play="replay.start($event.recording_id, $event)"
        @delete="deleteRecordingTarget = $event"
      />
      <TemplatePanel v-else-if="templateOpen" :serial="serial" @close="templateOpen = false" />
      <PlayerSettingsPanel
        v-else-if="settingsOpen"
        :touch-visible="touchVisible" :boxes-visible="tm.showBoxes.value"
        :auto-unlock-on-wake="p.autoUnlockOnWake.value"
        :virtual-nav-visible="virtualNavVisible"
        :clipboard-sync="p.clipboardSync.value"
        :window-busy="windowEffects.busy.value"
        @update:touch-visible="setTouchVisible"
        @update:boxes-visible="tm.setShow"
        @update:auto-unlock-on-wake="p.autoUnlockOnWake.value = $event"
        @update:virtual-nav-visible="playerSettings.setVirtualNavVisible(serial, $event)"
        @update:clipboard-sync="p.clipboardSync.value = $event"
        @close="settingsOpen = false"
      />
      </div>
      </template>
    </SplitLayout>


    <AlertDialog :open="deleteRecordingTarget !== null" @update:open="(v) => { if (!v) deleteRecordingTarget = null }">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除这条录制记录？</AlertDialogTitle>
          <AlertDialogDescription>含录像文件，不可撤销。</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction class="bg-destructive text-destructive-foreground hover:bg-destructive/90" @click="confirmDeleteRecording">
            删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
    <!-- 拖拽 APK 安装确认弹窗 -->
    <AppInstallDialog
      v-model:open="drop.installDialogOpen.value"
      :file="drop.candidateFile.value"
      :serial="serial"
    />

    <!-- 拖拽非 APK 保存到 Downloads 弹窗 -->
    <SaveToDownloadsDialog
      v-model:open="drop.saveDialogOpen.value"
      :file="drop.candidateFile.value"
      :serial="serial"
    />
  </div>
</template>

<style scoped>
.pseudo-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 50;
}
@media (max-width: 820px) {
  .task-layout.split-layout-open { overflow: hidden; }
  /* 底部抽屉浮层：任务面板略高一些，画面仍保留完整高度。 */
  .task-layout :deep(.split-layout-side) { height: min(62vh, 620px); }
}
.toolbar-compact .toolbar-optional, .toolbar-compact .toolbar-secondary { display: none !important; }
</style>
