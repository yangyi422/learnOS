import { onBeforeUnmount, ref, shallowRef } from 'vue'

/**
 * 统一的「加载 / 错误 / 重试 / 取消」资源封装。
 *
 * - `loaded` 区分「还没加载」与「已加载但为空」，避免首屏先闪空态；
 * - 每次 reload 会中止上一次请求，并丢弃过期响应（防竞态）；
 * - 组件卸载时自动中止。
 */
export function useAsyncResource<T>(loader: (signal: AbortSignal) => Promise<T>, options: { initial?: T | null } = {}) {
  const data = shallowRef<T | null>(options.initial ?? null)
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref('')
  let controller: AbortController | undefined
  let disposed = false

  async function reload(): Promise<T | null> {
    controller?.abort()
    const current = (controller = new AbortController())
    loading.value = true
    error.value = ''
    try {
      const result = await loader(current.signal)
      if (disposed || current !== controller) return null
      data.value = result
      loaded.value = true
      return result
    } catch (reason) {
      if (disposed || current.signal.aborted || current !== controller) return null
      error.value = reason instanceof Error ? reason.message : '加载失败，请重试。'
      return null
    } finally {
      if (!disposed && current === controller) loading.value = false
    }
  }

  function abort() {
    controller?.abort()
    controller = undefined
  }

  onBeforeUnmount(() => {
    disposed = true
    abort()
  })

  return { data, loading, loaded, error, reload, abort }
}
