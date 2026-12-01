<template>
  <PageShell variant="standard" class="bookshelf">
    <PageHeader title="电子书" description="上传并管理自己的 EPUB 和 PDF 电子书，记录阅读状态并支持 OPDS 阅读器访问。">
      <template #breadcrumbs>
        <nav class="library-breadcrumb" aria-label="当前位置">
          <RouterLink to="/explore/library">我的资料库</RouterLink><span>/</span>
          <RouterLink to="/explore/library/media">媒体中心</RouterLink><span>/</span>
          <span aria-current="page">电子书</span>
        </nav>
      </template>
      <template #actions>
        <RouterLink class="library-entry-link" to="/explore/library/media">返回媒体中心</RouterLink>
        <el-button type="primary" :loading="uploading" @click="fileInput?.click()">上传电子书</el-button>
        <input ref="fileInput" type="file" accept=".epub,.pdf" hidden @change="onPickFile" />
      </template>
    </PageHeader>

    <div class="shelf-toolbar">
      <div class="media-view-toggle" role="group" aria-label="书库视图">
        <button type="button" :aria-pressed="view === 'shelf'" @click="switchView('shelf')">书架</button>
        <button type="button" :aria-pressed="view === 'trash'" @click="switchView('trash')">回收站</button>
      </div>
      <form class="shelf-filters" @submit.prevent="applySearch">
        <el-input v-model="keyword" aria-label="搜索书名或作者" placeholder="搜索书名或作者" :maxlength="200" clearable @clear="clearSearch" />
        <el-select v-model="status" aria-label="筛选阅读状态" :empty-values="[null, undefined]" @change="load(1)">
          <el-option label="全部状态" value="" />
          <el-option v-for="(label, value) in readingStatuses" :key="value" :label="label" :value="value" />
        </el-select>
        <el-button native-type="submit">搜索</el-button>
      </form>
    </div>

    <el-alert v-if="actionError" :title="actionError" type="error" @close="actionError = ''" />
    <section class="shelf-results" :aria-busy="loading" aria-label="书籍">
      <p v-if="loading" class="shelf-muted" role="status">正在读取书库…</p>
      <div v-else-if="listError" class="shelf-error">
        <el-alert :title="listError" type="error" :closable="false" />
        <el-button @click="load(currentPage)">重试</el-button>
      </div>
      <el-empty v-else-if="!books.length" :description="emptyText" />
      <template v-else>
        <p class="shelf-muted" role="status">共 {{ total }} 本</p>
        <ul class="shelf-grid">
          <li v-for="book in books" :key="book.id">
            <button type="button" class="shelf-book" @click="openBook(book)">
              <span class="shelf-cover" aria-hidden="true">
                <span>{{ book.format.toUpperCase() }}</span>
                <img v-if="book.cover_mime && view === 'shelf'" :src="shelfCoverURL(book.id)" alt="" loading="lazy" @error="hideCover" />
              </span>
              <span class="shelf-book-text">
                <strong>{{ book.title }}</strong>
                <span v-if="book.authors" class="shelf-authors">{{ book.authors }}</span>
                <span class="shelf-status">{{ readingStatuses[book.reading_status] }}</span>
              </span>
            </button>
          </li>
        </ul>
        <el-pagination
          v-if="total > pageSize"
          layout="prev, pager, next" :current-page="currentPage"
          :page-size="pageSize" :total="total" :pager-count="5" @current-change="load"
        />
      </template>
    </section>

    <el-dialog
      :model-value="selected !== null" :title="selected?.title" width="min(520px, 92vw)"
      :show-close="!saving" :close-on-click-modal="!saving" :close-on-press-escape="!saving" @close="closeBook"
    >
      <template v-if="selected && draft">
        <p class="shelf-file-meta"><span>{{ selected.original_name }}</span> · {{ fileSize(selected.size) }}</p>
        <p v-if="selected.publisher" class="shelf-muted">{{ selected.publisher }}</p>
        <p v-if="selected.description" class="shelf-description">{{ selected.description }}</p>
        <el-alert v-if="editError" :title="editError" type="error" :closable="false" />
        <form v-if="view === 'shelf'" class="shelf-edit" @submit.prevent="saveBook">
          <label for="shelf-title">书名</label>
          <el-input id="shelf-title" v-model="draft.title" :maxlength="200" :disabled="saving" />
          <label for="shelf-authors">作者</label>
          <el-input id="shelf-authors" v-model="draft.authors" :maxlength="400" :disabled="saving" />
          <label for="shelf-status">阅读状态</label>
          <el-select id="shelf-status" v-model="draft.reading_status" aria-label="阅读状态" :disabled="saving">
            <el-option v-for="(label, value) in readingStatuses" :key="value" :label="label" :value="value" />
          </el-select>
          <div class="shelf-dialog-actions">
            <el-button type="primary" native-type="submit" :loading="saving" :disabled="!draft.title.trim()">保存</el-button>
            <a class="library-entry-link" :href="shelfFileURL(selected.id)">下载原文件</a>
            <el-button text type="danger" :disabled="saving" @click="moveBook('trash')">移入回收站</el-button>
          </div>
        </form>
        <div v-else class="shelf-dialog-actions">
          <el-button type="primary" :loading="saving" @click="moveBook('restore')">恢复到书架</el-button>
          <el-button text type="danger" :disabled="saving" @click="moveBook('purge')">永久删除</el-button>
        </div>
      </template>
    </el-dialog>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import PageHeader from '@/components/PageHeader.vue'
import PageShell from '@/components/PageShell.vue'
import {
  changeShelfBook, editShelfBook, listShelf, readingStatuses, shelfCoverURL,
  shelfFileURL, uploadShelfBook, type ReadingStatus, type ShelfBook, type ShelfEdit,
} from '@/api/bookshelf'
import '@/library.css'

const fileInput = ref<HTMLInputElement>()
const books = ref<ShelfBook[]>([])
const selected = ref<ShelfBook | null>(null)
const draft = ref<ShelfEdit | null>(null)
const view = ref<'shelf' | 'trash'>('shelf')
const keyword = ref('')
const status = ref<ReadingStatus | ''>('')
const currentPage = ref(1)
const pageSize = ref(24)
const total = ref(0)
const search = ref('')
const loading = ref(false)
const uploading = ref(false)
const saving = ref(false)
const listError = ref('')
const actionError = ref('')
const editError = ref('')
let listRequest: AbortController | undefined

const emptyText = computed(() => {
  if (search.value || status.value) return '没有符合条件的书籍'
  return view.value === 'trash' ? '回收站为空' : '书架还没有书籍。可上传 EPUB 或 PDF，单个文件最多 32 MiB。'
})

async function load(page: number) {
  listRequest?.abort()
  const request = new AbortController()
  listRequest = request
  loading.value = true
  listError.value = ''
  currentPage.value = page
  try {
    const result = await listShelf(new URLSearchParams({
      page: String(page), q: search.value, status: status.value, view: view.value,
    }), request.signal)
    if (request.signal.aborted) return
    const lastPage = Math.max(1, Math.ceil(result.total / result.page_size))
    if (page > lastPage) {
      await load(lastPage)
      return
    }
    books.value = result.items
    total.value = result.total
    pageSize.value = result.page_size
  } catch (error) {
    if (!request.signal.aborted) listError.value = message(error)
  } finally {
    if (listRequest === request) loading.value = false
  }
}

function applySearch() {
  search.value = keyword.value.trim()
  void load(1)
}

function clearSearch() {
  keyword.value = ''
  applySearch()
}

function switchView(next: 'shelf' | 'trash') {
  if (next === view.value) return
  view.value = next
  void load(1)
}

async function onPickFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  actionError.value = ''
  if (file.size > 32 * 1024 * 1024) {
    actionError.value = '单个文件最多 32 MiB。'
    return
  }
  uploading.value = true
  try {
    await uploadShelfBook(file)
    ElMessage.success('已上传到书架')
    if (!selected.value) {
      view.value = 'shelf'
      keyword.value = ''
      search.value = ''
      status.value = ''
    }
    await load(selected.value ? currentPage.value : 1)
  } catch (error) {
    actionError.value = message(error)
  } finally {
    uploading.value = false
  }
}

function openBook(book: ShelfBook) {
  selected.value = book
  draft.value = {
    title: book.title, authors: book.authors, reading_status: book.reading_status, version: book.version,
  }
  editError.value = ''
}

function closeBook() {
  if (!saving.value) selected.value = null
}

async function updateBook(operation: () => Promise<unknown>, success: string) {
  if (saving.value) return
  saving.value = true
  editError.value = ''
  try {
    await operation()
    selected.value = null
    ElMessage.success(success)
    await load(currentPage.value)
  } catch (error) {
    editError.value = message(error)
  } finally {
    saving.value = false
  }
}

function saveBook() {
  const book = selected.value
  const input = draft.value
  if (!book || !input || !input.title.trim()) return
  void updateBook(() => editShelfBook(book.id, input), '书籍已保存')
}

async function moveBook(action: 'trash' | 'restore' | 'purge') {
  const book = selected.value
  if (!book || saving.value) return
  if (action === 'purge') {
    try {
      await ElMessageBox.confirm('书籍记录和原文件将永久删除。', '永久删除这本书？', {
        type: 'warning', confirmButtonText: '永久删除', cancelButtonText: '取消', confirmButtonClass: 'el-button--danger',
      })
    } catch {
      return
    }
  }
  const labels = { trash: '已移入回收站', restore: '已恢复到书架', purge: '已永久删除' }
  await updateBook(() => changeShelfBook(book, action), labels[action])
}

function hideCover(event: Event) {
  (event.target as HTMLImageElement).hidden = true
}

function message(error: unknown) {
  return error instanceof Error ? error.message : '书库操作失败，请重试。'
}

function fileSize(size: number) {
  return size >= 1024 * 1024 ? `${(size / (1024 * 1024)).toFixed(1)} MiB` : `${Math.max(1, Math.round(size / 1024))} KiB`
}

onMounted(() => load(1))
onBeforeUnmount(() => listRequest?.abort())
</script>

<style scoped>
.shelf-toolbar,
.shelf-filters,
.shelf-dialog-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-3);
}
.shelf-toolbar { justify-content: space-between; margin-bottom: var(--space-4); }
.shelf-filters { flex: 1 1 400px; justify-content: flex-end; }
.shelf-filters .el-input { width: min(230px, 100%); }
.shelf-filters .el-select { width: 132px; }
.shelf-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
  margin: 0 0 var(--space-5);
  padding: 0;
  list-style: none;
}
.shelf-book {
  width: 100%;
  min-height: 112px;
  display: flex;
  align-items: center;
  gap: var(--space-4);
  padding: var(--space-3);
  background: var(--color-surface);
  color: var(--color-text);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-surface);
  box-shadow: var(--studio-card-shadow);
  font: inherit;
  text-align: start;
  cursor: pointer;
}
.shelf-book:hover { border-color: var(--control-border-hover); box-shadow: var(--studio-card-shadow-hover); }
.shelf-book:focus-visible { outline: 2px solid var(--color-link); outline-offset: 3px; }
.shelf-cover {
  display: grid;
  place-items: center;
  position: relative;
  overflow: hidden;
  flex: 0 0 60px;
  aspect-ratio: 3 / 4;
  border-radius: 6px;
  background: var(--color-surface-subtle);
  color: var(--color-text-secondary);
  font-size: 12px;
  font-weight: 600;
}
.shelf-cover img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; background: var(--color-surface-subtle); }
.shelf-book-text { min-width: 0; display: grid; justify-items: start; gap: var(--space-1); }
.shelf-book-text strong,
.shelf-authors { overflow-wrap: anywhere; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden; }
.shelf-muted,
.shelf-authors { color: var(--color-text-secondary); font-size: var(--font-small, 13px); }
.shelf-status {
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  background: var(--color-surface-subtle);
  color: var(--color-text-secondary);
  font-size: 12px;
}
.shelf-edit,
.shelf-error { display: grid; justify-items: start; gap: var(--space-2); }
.shelf-edit { margin-top: var(--space-3); }
.shelf-edit .el-select { width: 100%; }
.shelf-edit label { font-weight: 600; }
.shelf-dialog-actions { margin-top: var(--space-3); }
.shelf-dialog-actions > .el-button { margin: 0; }
.shelf-file-meta,
.shelf-description { overflow-wrap: anywhere; }
.shelf-description { max-height: 8rem; overflow: auto; white-space: pre-wrap; }
:deep(.el-dialog__title) { overflow-wrap: anywhere; }
@media (max-width: 700px) {
  .shelf-grid { grid-template-columns: minmax(0, 1fr); }
  .shelf-filters { justify-content: flex-start; }
  .shelf-filters .el-input { width: 100%; }
}
</style>
