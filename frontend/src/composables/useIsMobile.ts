import { useMediaQuery } from '@vueuse/core'

/**
 * 移动端断点（与 Tailwind 的 md 变体一致）。
 * 小于该宽度时使用手机端外壳：隐藏左侧菜单、改用底部标签栏，
 * 由各页面按需切换为单列 / 纵向堆叠布局。
 */
export const MOBILE_MAX_WIDTH = 767

export function useIsMobile() {
  return useMediaQuery(`(max-width: ${MOBILE_MAX_WIDTH}px)`)
}
