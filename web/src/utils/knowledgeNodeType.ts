export const knowledgeNodeTypes = ['foundation', 'core', 'deepening', 'application', 'extension'] as const

export type KnowledgeNodeType = typeof knowledgeNodeTypes[number]

const labels: Record<KnowledgeNodeType, string> = {
  foundation: '基础',
  core: '核心',
  deepening: '深化',
  application: '应用',
  extension: '扩展',
}

export function knowledgeNodeTypeText(type: KnowledgeNodeType | string): string {
  return labels[type as KnowledgeNodeType] ?? '知识节点'
}

export function isKnowledgeNodeType(value: string): value is KnowledgeNodeType {
  return knowledgeNodeTypes.includes(value as KnowledgeNodeType)
}

export function knowledgeDepthText(depth: number): string {
  return ({ 1: '入门层', 2: '基础层', 3: '进阶层', 4: '深入层', 5: '专题层' } as Record<number, string>)[depth] ?? `第 ${depth} 层`
}

const cognitiveLevelLabels: Record<string, string> = {
  unseen: '未接触',
  exposed: '已接触',
  recognize: '识别',
  understand: '理解',
  apply: '应用',
  transfer: '迁移',
}

/** 认知层级的统一中文标签，学习域各视图共用同一份映射。 */
export function cognitiveLevelText(level: string): string {
  return cognitiveLevelLabels[level] ?? '未知'
}

const misconceptionEventLabels: Record<string, string> = {
  observed: 'AI 推测',
  resolved: '挑战验证已修正',
  reopened: '再次出现',
  user_confirmed: '用户确认',
  user_corrected: '用户纠正',
  ignored: '用户忽略',
}

/** 误区事件类型标签。 */
export function misconceptionEventText(type: string): string {
  return misconceptionEventLabels[type] ?? type
}

/** 误区审阅状态标签；重复出现的 AI 推测会标注出现次数。 */
export function misconceptionReviewText(status: string, occurrences: number): string {
  if (status === 'user_confirmed') return '用户确认'
  if (status === 'user_corrected') return '用户已纠正'
  if (status === 'ignored') return '已忽略'
  return occurrences >= 2 ? 'AI 推测 · 重复出现' : 'AI 推测'
}

/** 误区审阅状态对应的标签色。 */
export function misconceptionReviewTagType(status: string): 'success' | 'warning' | 'info' {
  return status === 'user_confirmed' ? 'success' : status === 'ai_inferred' ? 'warning' : 'info'
}
