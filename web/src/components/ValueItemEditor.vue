<template>
  <el-dialog v-model="visible" align-center :title="item ? '编辑物品' : '新增物品'" width="560px" class="value-editor-dialog" :close-on-click-modal="false" :close-on-press-escape="!saving" :show-close="!saving">
    <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon />
    <el-form label-position="top" @submit.prevent="save">
      <el-form-item label="物品名称" for="value-name" required><el-input id="value-name" v-model="form.name" maxlength="100" :disabled="saving" /></el-form-item>
      <div class="value-form-grid"><el-form-item label="购买价格 · CNY" for="value-price" required><el-input id="value-price" v-model="form.price" inputmode="decimal" placeholder="0.00" :disabled="saving" /></el-form-item><el-form-item label="购买日期" for="value-date" required><el-input id="value-date" v-model="form.purchase_date" type="date" min="1900-01-01" :max="today" :disabled="saving" /></el-form-item></div>
      <div class="value-form-grid"><el-form-item label="分类" for="value-category"><el-select id="value-category" v-model="form.category" filterable allow-create default-first-option :disabled="saving" placeholder="选择或输入自定义分类"><el-option v-for="c in allCategories" :key="c" :label="c" :value="c" /></el-select><small>输入新分类名称并按 Enter</small></el-form-item><el-form-item label="图标" for="value-icon"><el-select id="value-icon" v-model="form.icon" filterable allow-create default-first-option :disabled="saving"><el-option v-for="icon in icons" :key="icon" :value="icon" :label="icon" /></el-select><small>可输入其他 Emoji</small></el-form-item></div>
      <el-form-item label="预计使用年限 · 可选" for="value-lifetime"><el-input id="value-lifetime" v-model="form.lifetime" inputmode="numeric" placeholder="1–100 整数年" :disabled="saving"><template #append>年</template></el-input><small>从购买日起计算，仅作个人使用目标，不代表折旧。</small></el-form-item>
      <el-form-item label="备注" for="value-note"><el-input id="value-note" v-model="form.note" type="textarea" :rows="3" maxlength="4000" :disabled="saving" /></el-form-item>
    </el-form>
    <template #footer><el-button :disabled="saving" @click="visible = false">取消</el-button><el-button type="primary" :loading="saving" @click="save">保存物品</el-button></template>
  </el-dialog>
</template>
<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { parseAssetYuan } from '@/api/assets'
import { localCalendarDate } from '@/utils/projectTasks'
import { saveValueItem, type ValueItem } from '@/api/valueItems'
const visible = defineModel<boolean>({ required: true })
const props = defineProps<{ item?: ValueItem; categories?: string[] }>()
const emit = defineEmits<{ saved: [item: ValueItem] }>()
const defaults = ['未分类', '电子产品', '交通工具', '家用电器', '生活用品', '其他']
const allCategories = computed(() => [...new Set([...defaults, ...(props.categories ?? []), ...(props.item ? [props.item.category] : [])])])
const icons = ['📦', '📱', '💻', '🎧', '📷', '🚲', '🚗', '🧊', '🧹', '🪑', '⌚', '🎒']
const today = ref(localCalendarDate()), saving = ref(false), error = ref('')
const form = reactive({ name: '', price: '', purchase_date: '', category: '', icon: '', note: '', lifetime: '' })
watch(visible, open => {
  if (!open) return
  today.value = localCalendarDate(); error.value = ''
  const item = props.item, minor = BigInt(item?.purchase_price_minor ?? '0')
  Object.assign(form, { name: item?.name ?? '', price: item ? `${minor/100n}.${String(minor%100n).padStart(2,'0')}` : '', purchase_date: item?.purchase_date ?? today.value, category: item?.category ?? '未分类', icon: item?.icon ?? '📦', note: item?.note ?? '', lifetime: item?.expected_lifetime?.toString() ?? '' })
})
async function save() {
  if (saving.value) return
  error.value = ''
  try {
    const price = parseAssetYuan(form.price), lifetime = form.lifetime.trim() === '' ? null : Number(form.lifetime)
    if (!form.name.trim() || !form.purchase_date || form.purchase_date < '1900-01-01' || form.purchase_date > localCalendarDate() || price === null || [...form.category.trim()].length > 40 || [...form.icon.trim()].length > 16 || (lifetime !== null && (!/^\d+$/.test(form.lifetime.trim()) || !Number.isInteger(lifetime) || lifetime < 1 || lifetime > 100))) throw new Error('请填写名称、有效金额和不晚于今天的购买日期；预计年限为 1–100 整数年或留空。')
    saving.value = true
    const item = await saveValueItem(props.item?.id, { name: form.name.trim(), purchase_price_minor: price.toString(), purchase_date: form.purchase_date, category: form.category.trim(), icon: form.icon.trim(), note: form.note, expected_lifetime: lifetime, version: props.item?.version })
    visible.value = false; ElMessage.success('物品已保存'); emit('saved', item)
  } catch (e) { error.value = e instanceof Error ? e.message : '保存失败，请重试。' } finally { saving.value = false }
}
</script>
<style scoped>
.value-form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.el-select { width: 100%; }
small { display: block; margin-top: 5px; font-size: var(--font-meta); color: var(--text-secondary); line-height: 1.5; }
:global(.value-editor-dialog.el-dialog) { max-width: calc(100vw - 24px); max-height: calc(100dvh - 32px); overflow-y: auto; }
@media (max-width: 500px) { .value-form-grid { grid-template-columns: 1fr; gap: 0; } }
</style>
