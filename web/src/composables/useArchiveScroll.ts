import { nextTick, watch } from 'vue'
import { onBeforeRouteLeave, useRoute } from 'vue-router'

// Only in-memory positions; no private query or content is persisted to storage.
const MAX_POSITIONS = 50
const positions = new Map<string, number>()

// The map is a cache, not a history log: keep the most recent routes only.
function remember(key: string, top: number) {
  positions.delete(key)
  positions.set(key, top)
  while (positions.size > MAX_POSITIONS) {
    const oldest = positions.keys().next()
    if (oldest.done) break
    positions.delete(oldest.value)
  }
}
export function useArchiveScroll() {
  const route = useRoute()
  let pending = true
  // 归档位置按路由路径记录：同一路径下的查询参数变化不再产生新条目。
  let currentKey = route.matched[0]?.path ?? route.path
  // 实际滚动的是 document（window），不是 .main-content 容器。
  const save = (key: string) => { remember(key, window.scrollY) }
  watch(() => route.fullPath, () => {
    const next = route.matched[0]?.path ?? route.path
    if (next === currentKey) save(currentKey)
    currentKey = next
    pending = true
  }, { flush: 'sync' })
  onBeforeRouteLeave(() => save(currentKey))
  return async () => {
    if (!pending) return
    const key = currentKey
    await nextTick()
    if (key !== currentKey) return
    pending = false
    window.scrollTo({ top: positions.get(key) ?? 0, behavior: 'instant' })
  }
}
