<script setup lang="ts">
import { Braces, Bot, ListChecks, Settings, Smartphone } from 'lucide-vue-next'
import { RouterLink, useRoute } from 'vue-router'

const route = useRoute()

const tabs = [
  { label: '设备', to: '/', icon: Smartphone, match: (path: string) => path === '/' || path.startsWith('/player') || path.startsWith('/files') || path.startsWith('/dashboard') },
  { label: '任务', to: '/tasks', icon: ListChecks, match: (path: string) => path.startsWith('/tasks') },
  { label: 'AI', to: '/ai-integration', icon: Bot, match: (path: string) => path.startsWith('/ai-integration') },
  { label: 'API', to: '/api', icon: Braces, match: (path: string) => path.startsWith('/api') && path !== '/api-docs.html' },
  { label: '设置', to: '/settings/general', icon: Settings, match: (path: string) => path.startsWith('/settings') },
]
</script>

<template>
  <nav
    class="fixed inset-x-0 bottom-0 z-40 border-t border-slate-200/80 bg-white/90 pb-[env(safe-area-inset-bottom)] backdrop-blur-2xl dark:border-white/10 dark:bg-slate-950/90 md:hidden"
    aria-label="手机端主导航"
  >
    <div class="mx-auto flex h-14 max-w-lg items-stretch">
      <RouterLink
        v-for="tab in tabs"
        :key="tab.to"
        :to="tab.to"
        class="flex min-w-0 flex-1 flex-col items-center justify-center gap-0.5 text-[10px] font-medium transition-colors"
        :class="tab.match(route.path) ? 'text-blue-600 dark:text-blue-400' : 'text-slate-500 dark:text-slate-400'"
        :aria-current="tab.match(route.path) ? 'page' : undefined"
      >
        <component :is="tab.icon" class="h-5 w-5" />
        <span class="truncate">{{ tab.label }}</span>
      </RouterLink>
    </div>
  </nav>
</template>
