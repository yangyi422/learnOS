<template>
  <el-dialog
    :model-value="modelValue"
    append-to-body
    title="导入钱迹 CSV 与批次管理"
    width="680px"
    align-center
    :close-on-click-modal="!busy"
    :close-on-press-escape="!busy"
    class="finance-dialog"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="import-dialog-body">
      <section class="import-section">
        <p class="finance-muted">UTF-8 / BOM · 钱迹原始 18 列 · 最大 10 MB、50000 条。导入仅写本机数据库，不发送给 AI，且不会误删已通过快捷指令或手工记录的账目。</p>
        <el-form label-position="top" @submit.prevent="preview">
          <el-form-item label="目标账本名称">
            <el-input v-model="ledgerName" :disabled="busy" maxlength="120" placeholder="例如：钱迹个人账本；同一账本每次使用相同名称" />
          </el-form-item>
          <el-form-item label="CSV 文件">
            <input ref="fileInput" :disabled="busy" type="file" accept=".csv,text/csv" aria-label="选择钱迹 CSV" @change="chooseFile" />
          </el-form-item>
          <el-checkbox v-model="complete" :disabled="busy">这是明确日期范围内的完整导出</el-checkbox>
          <p class="finance-muted">默认按增量导入，缺失交易保留。只有确认无筛选且完整导出时才检查缺失 ID。</p>
          <el-date-picker
            v-if="complete"
            v-model="scope"
            :disabled="busy"
            type="daterange"
            value-format="YYYY-MM-DD"
            start-placeholder="完整范围开始"
            end-placeholder="完整范围结束"
            aria-label="完整导出范围"
          />
          <div class="import-actions">
            <el-button type="primary" :loading="busy" :disabled="!file || !ledgerName.trim() || (complete && !scope?.length)" @click="preview">校验并预览</el-button>
          </div>
        </el-form>
      </section>

      <section v-if="previewData" class="import-section import-preview-box">
        <h4>导入预览</h4>
        <p>文件 {{ previewData.parse.total }} 条 · 收入 {{ previewData.parse.income }} · 支出 {{ previewData.parse.expense }} · 转账 {{ previewData.parse.transfer }}</p>
        <p v-if="previewData.parse.invalid">异常记录 {{ previewData.parse.invalid }} 条；需修正后重新预览。</p>
        <p v-if="previewData.parse.from">日期 {{ previewData.parse.from }} 至 {{ previewData.parse.to }}</p>
        <el-alert v-if="previewData.parse.errors.length" title="文件校验失败，尚未导入。最多展示 100 条错误。" type="error" :closable="false" />
        <ul v-if="previewData.parse.errors.length" class="finance-errors">
          <li v-for="(e, i) in previewData.parse.errors" :key="i">第 {{ e.line }} 行：{{ e.message }}</li>
        </ul>
        <template v-if="previewData.batch">
          <p>新增 {{ previewData.batch.added }} · 更新 {{ previewData.batch.updated }} · 未变化 {{ previewData.batch.unchanged }} · {{ previewData.batch.complete_scope ? '范围内缺失 ' + previewData.batch.missing : '缺失：未核验（增量导出）' }}</p>
          <p v-for="w in previewData.warnings" :key="w" class="finance-muted">{{ w }}</p>
          <div class="finance-preview-rows">
            <p v-for="a in previewData.sample" :key="a.external_id">{{ a.occurred_at }} · {{ kindLabel(a.kind) }} {{ financeMoney(a.amount_minor) }} {{ a.currency }} · {{ a.category }} · {{ a.note }}</p>
          </div>
          <el-checkbox v-if="previewData.batch.missing" v-model="removeMissing" :disabled="busy">我已核对导出范围完整、交易 ID 稳定，移除范围内缺失的旧交易</el-checkbox>
          <div class="import-actions">
            <el-button type="primary" :loading="busy" @click="commit">确认导入</el-button>
            <span class="finance-muted">可按批次倒序撤销；预览有效期 24 小时。</span>
          </div>
        </template>
      </section>

      <section v-if="batches.length" class="import-section">
        <h4>导入批次历史</h4>
        <div v-for="b in batches" :key="b.id" class="import-batch-row">
          <div>
            <strong>{{ b.filename }}</strong>
            <p class="finance-muted">{{ localTime(b.imported_at || b.created_at) }} · {{ batchLabel(b.status) }} · 新增 {{ b.added }} / 更新 {{ b.updated }} / 未变 {{ b.unchanged }}</p>
          </div>
          <el-button v-if="b.status === 'imported'" text :disabled="busy || b.id !== latestImported" @click="undo(b)">撤销批次</el-button>
        </div>
      </section>
    </div>

    <template #footer>
      <el-button :disabled="busy" @click="emit('update:modelValue', false)">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  financeMoney,
  importFinance,
  kindLabel,
  previewFinance,
  undoFinance,
  type Batch,
  type Preview,
} from '@/api/finance'

const props = defineProps<{
  modelValue: boolean
  defaultLedgerName: string
  batches: Batch[]
}>()

const emit = defineEmits<{
  'update:modelValue': [open: boolean]
  imported: [ledgerName: string]
  undone: []
}>()

const file = ref<File>()
const fileInput = ref<HTMLInputElement>()
const ledgerName = ref(props.defaultLedgerName || '钱迹个人账本')
const complete = ref(false)
const scope = ref<string[] | null>(null)
const previewData = ref<Preview>()
const removeMissing = ref(false)
const busy = ref(false)

const latestImported = computed(() => props.batches.find(b => b.status === 'imported')?.id)
const localTime = (s: string) => (s ? new Date(s).toLocaleString('zh-CN') : '')
const batchLabel = (s: string) => ({ preview: '待确认', imported: '已导入', undone: '已撤销' })[s as 'preview'] ?? s

watch(() => props.defaultLedgerName, v => { if (v && !previewData.value) ledgerName.value = v })
watch([ledgerName, complete, scope], () => { previewData.value = undefined; removeMissing.value = false }, { deep: true })

function chooseFile(e: Event) {
  file.value = (e.target as HTMLInputElement).files?.[0]
  previewData.value = undefined
}

async function preview() {
  if (busy.value || !file.value) return
  busy.value = true
  previewData.value = undefined
  removeMissing.value = false
  const form = new FormData()
  form.set('file', file.value)
  form.set('ledger_name', ledgerName.value.trim())
  form.set('complete_scope', String(complete.value))
  if (complete.value && scope.value?.length === 2) {
    form.set('scope_from', scope.value[0]!)
    form.set('scope_to', scope.value[1]!)
  }
  try {
    previewData.value = await previewFinance(form)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '校验预览失败')
  } finally {
    busy.value = false
  }
}

async function commit() {
  const b = previewData.value?.batch
  if (!b || busy.value) return
  if (removeMissing.value) {
    try {
      await ElMessageBox.confirm(`移除 ${b.missing} 条缺失交易？请确认这份文件是 ${b.scope_from} 至 ${b.scope_to} 的完整导出。`, '确认移除缺失账目', {
        confirmButtonText: '确认完整并移除',
        cancelButtonText: '取消',
        type: 'warning',
      })
    } catch {
      return
    }
  }
  busy.value = true
  try {
    await importFinance(b.id, removeMissing.value)
    previewData.value = undefined
    ElMessage.success('账本已导入')
    emit('imported', ledgerName.value.trim())
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '导入失败')
  } finally {
    busy.value = false
  }
}

async function undo(b: Batch) {
  if (busy.value) return
  try {
    await ElMessageBox.confirm(`撤销「${b.filename}」并恢复本批次影响的交易？`, '撤销导入', {
      confirmButtonText: '撤销批次',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  busy.value = true
  try {
    await undoFinance(b.id)
    previewData.value = undefined
    ElMessage.success('已撤销该批次')
    emit('undone')
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '撤销失败')
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.import-dialog-body { display: flex; flex-direction: column; gap: var(--space-5); max-height: 70vh; overflow-y: auto; }
.import-section h4 { margin: 0 0 var(--space-2); font-size: 15px; font-weight: 600; }
.import-actions { display: flex; align-items: center; gap: var(--space-3); margin-top: var(--space-3); flex-wrap: wrap; }
.import-preview-box {
  padding: var(--space-4); border-radius: var(--radius-field);
  background: color-mix(in srgb, var(--color-text) 4%, transparent);
}
.import-batch-row {
  display: flex; justify-content: space-between; align-items: center; gap: var(--space-3);
  padding: var(--space-3) 0;
}
.import-batch-row p { margin: 4px 0 0; }
</style>
