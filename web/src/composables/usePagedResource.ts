import { computed, onBeforeUnmount, ref } from 'vue'

export interface PagedResult<T> {
  items: T[]
  total?: number
}

/**
 * 偏移分页资源：首屏加载 + 「加载更多」追加，带序号防竞态与卸载取消。
 *
 * loader 收到 { offset, limit, signal }，返回 { items, total }。
 * `loaded` 用于区分「尚未加载」与「已加载但为空」。
 */
export function usePagedResource<T>(
  loader: (params: { offset: number; limit: number; signal: AbortSignal }) => Promise<PagedResult<T>>,
  options: { pageSize?: number } = {},
) {
  const pageSize = options.pageSize ?? 20
  const items = ref<T[]>([]) as import('vue').Ref<T[]>
  const total = ref(0)
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref('')
  let controller: AbortController | undefined
  let disposed = false

  const hasMore = computed(() => loaded.value && items.value.length < total.value)

  async function load(): Promise<void> {
    controller?.abort()
    const current = (controller = new AbortController())
    loading.value = true
    error.value = ''
    try {
      const result = await loader({ offset: 0, limit: pageSize, signal: current.signal })
      if (disposed || current !== controller) return
      items.value = result.items
      total.value = result.total ?? result.items.length
      loaded.value = true
    } catch (reason) {
      if (disposed || current.signal.aborted || current !== controller) return
      error.value = reason instanceof Error ? reason.message : '加载失败，请重试。'
    } finally {
      if (!disposed && current === controller) loading.value = false
    }
  }

  async function loadMore(): Promise<void> {
    if (loading.value || !hasMore.value) return
    controller?.abort()
    const current = (controller = new AbortController())
    loading.value = true
    error.value = ''
    try {
      const result = await loader({ offset: items.value.length, limit: pageSize, signal: current.signal })
      if (disposed || current !== controller) return
      items.value = [...items.value, ...result.items]
      total.value = result.total ?? total.value
    } catch (reason) {
      if (disposed || current.signal.aborted || current !== controller) return
      error.value = reason instanceof Error ? reason.message : '加载失败，请重试。'
    } finally {
      if (!disposed && current === controller) loading.value = false
    }
  }

  function reset() {
    controller?.abort()
    controller = undefined
    items.value = []
    total.value = 0
    loaded.value = false
    loading.value = false
    error.value = ''
  }

  onBeforeUnmount(() => {
    disposed = true
    controller?.abort()
  })

  return { items, total, loading, loaded, error, hasMore, load, loadMore, reset }
}
