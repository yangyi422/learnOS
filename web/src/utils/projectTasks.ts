import type { ProjectTask, TaskPriority, TodayView } from '@/api/projects'

export function localCalendarDate(date: Date = new Date()): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

// 优先级文案在全站只有一份来源：看板卡片、任务抽屉与收集箱转任务共用。
export function taskPriorityLabel(priority: TaskPriority): string {
  return { high: 'P1', normal: 'P2', low: 'P3' }[priority] ?? 'P2'
}

// due_date is a calendar date, never a UTC instant. Accept legacy API values
// with a time suffix without converting the stored calendar day.
export function taskDueDate(value: string | null): string | null {
  if (!value || !/^\d{4}-\d{2}-\d{2}(?:$|T)/.test(value)) return null
  const date = value.slice(0, 10)
  // 0001-01-01 是数据库空日期的产物、1901-01-01 是日期面板的退化显示，都按“未设置”处理。
  return date.startsWith('0001-') || date.startsWith('1901-') ? null : date
}

export function groupTodayTasks(view: TodayView | null, date: string) {
  const groups: { key: string; title: string; tasks: ProjectTask[] }[] = [
    { key: 'overdue', title: '已逾期', tasks: [] },
    { key: 'due', title: '今天到期', tasks: [] },
    { key: 'doing', title: '正在进行', tasks: [] },
    { key: 'next', title: '下一步', tasks: [] },
  ]
  const seen = new Set<number>()
  for (const task of [...(view?.due ?? []), ...(view?.doing ?? []), ...(view?.next ?? [])]) {
    if (seen.has(task.id) || task.status === 'done') continue
    seen.add(task.id)
    const due = taskDueDate(task.due_date)
    const group = due && due < date ? 0 : due === date ? 1 : task.status === 'doing' ? 2 : task.status === 'next' ? 3 : -1
    if (group >= 0) groups[group]!.tasks.push(task)
  }
  for (const group of groups) {
    group.tasks.sort((a, b) => (taskDueDate(a.due_date) ?? '9999').localeCompare(taskDueDate(b.due_date) ?? '9999') || a.sort_order - b.sort_order || a.id - b.id)
  }
  return groups
}
