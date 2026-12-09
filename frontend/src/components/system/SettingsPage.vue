<script setup lang="ts">
import { Info, MessageSquare, Package, Server, SlidersHorizontal } from 'lucide-vue-next'
import { RouterLink, useRoute } from 'vue-router'

defineProps<{ title: string, description?: string }>()

const route = useRoute()
const items = [
  { label: '通用', to: '/settings/general', icon: SlidersHorizontal },
  { label: '服务', to: '/settings/service', icon: Server },
  { label: '依赖', to: '/settings/dependencies', icon: Package },
  { label: '反馈', to: '/settings/feedback', icon: MessageSquare },
  { label: '关于', to: '/settings/about', icon: Info },
]
</script>

<template>
  <div class="h-full overflow-y-auto">
    <!-- 手机端：左侧菜单被底部标签栏替代，设置二级页面用横向标签切换 -->
    <nav class="sticky top-0 z-10 flex gap-2 overflow-x-auto border-b bg-background/90 px-4 py-2 backdrop-blur md:hidden" aria-label="设置页面">
      <RouterLink
        v-for="item in items"
        :key="item.to"
        :to="item.to"
        class="flex shrink-0 items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-medium transition-colors"
        :class="route.path === item.to ? 'bg-blue-600 text-white' : 'bg-slate-100 text-slate-600 dark:bg-white/10 dark:text-slate-300'"
      >
        <component :is="item.icon" class="h-3.5 w-3.5" />
        {{ item.label }}
      </RouterLink>
    </nav>
    <main class="mx-auto w-full max-w-4xl px-4 py-6 sm:px-8">
      <header class="mb-6">
        <h1 class="text-2xl font-bold tracking-tight">{{ title }}</h1>
        <p v-if="description" class="mt-1 text-sm text-muted-foreground">{{ description }}</p>
      </header>
      <slot />
    </main>
  </div>
</template>
