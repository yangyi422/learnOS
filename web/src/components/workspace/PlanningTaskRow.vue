<template>
  <article class="plan-task" :data-task-id="task.id">
    <button class="plan-task__complete" type="button" :disabled="busy" :aria-label="'完成任务：' + task.title" @click="$emit('complete', task)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path d="m5 12 4 4L19 6" /></svg></button>
    <div class="plan-task__copy">
      <button type="button" class="plan-task__title" @click="$emit('open', task)">{{ task.title }}</button>
      <p class="plan-task__meta"><span>{{ task.project_title }}</span><span v-if="context === 'all'">{{ contextLabel(task.effective_context) }}</span></p>
      <p v-if="task.due_date" class="plan-task__date" :class="{ 'is-overdue': task.due_date < date }">{{ task.due_date < date ? '已逾期' : task.due_date === date ? '今天截止' : '截止' }} {{ task.due_date }}</p>
      <p v-if="task.plan_date && task.plan_date !== date" class="plan-task__meta">{{ task.plan_date < date ? '原计划' : '计划' }} {{ task.plan_date }}</p>
    </div>
    <div class="plan-task__actions">
      <button v-if="!planned" type="button" class="plan-task__today" :disabled="busy" @click="$emit('today', task)">加入今天</button>
      <el-dropdown trigger="click" @command="(command: string) => command === 'remove' ? $emit('remove', task) : $emit('schedule', task)">
        <button type="button" class="plan-task__more" :disabled="busy" :aria-label="'任务安排操作：' + task.title"><svg viewBox="0 0 24 24" aria-hidden="true" fill="currentColor"><circle cx="5" cy="12" r="1.5"/><circle cx="12" cy="12" r="1.5"/><circle cx="19" cy="12" r="1.5"/></svg></button>
        <template #dropdown><el-dropdown-menu><el-dropdown-item command="schedule">重新安排日期</el-dropdown-item><el-dropdown-item v-if="planned" command="remove">移出今天</el-dropdown-item></el-dropdown-menu></template>
      </el-dropdown>
    </div>
  </article>
</template>
<script setup lang="ts">
import type { PlanningTask } from '@/api/workspace'
import type { WorkspaceContext } from '@/workspace-context'
defineProps<{ task: PlanningTask; date: string; context: WorkspaceContext; planned?: boolean; busy: boolean }>()
defineEmits<{ complete: [task: PlanningTask]; open: [task: PlanningTask]; today: [task: PlanningTask]; schedule: [task: PlanningTask]; remove: [task: PlanningTask] }>()
function contextLabel(value: string) { return value === 'work' ? '工作' : value === 'life' ? '生活' : '未分类' }
</script>
<style scoped>
.plan-task { display:flex; align-items:flex-start; gap:12px; padding:12px 10px; margin-inline:-10px; border-radius:12px; transition:background-color 140ms ease, transform var(--motion-fast) var(--ease-spring); }
.plan-task:hover { background:var(--color-surface); }
.plan-task__complete { flex:none; display:grid; place-items:center; width:20px; height:20px; margin-top:3px; padding:0; border:1.5px solid var(--control-border-hover); border-radius:50%; background:transparent; color:transparent; cursor:pointer; transition:transform var(--motion-spring) var(--ease-spring), border-color 140ms ease, background-color 140ms ease, color 140ms ease; }
.plan-task__complete svg { width:12px; height:12px; stroke-width:2.4; transform:scale(.72); transition:transform var(--motion-spring) var(--ease-spring); }
.plan-task__complete:hover { transform:scale(1.14); border-color:var(--home-primary); background:var(--home-primary); color:var(--home-primary-text); }
.plan-task__complete:hover svg { transform:scale(1); }
.plan-task__complete:active { transform:scale(.84); }
.plan-task__more { flex:none; display:grid; place-items:center; width:28px; height:28px; padding:0; border:1px solid transparent; border-radius:8px; background:transparent; color:var(--home-muted); cursor:pointer; }
.plan-task__more svg { width:16px; height:16px; }
.plan-task__more:hover { background:var(--home-tint); color:var(--home-ink); }
.plan-task__copy { flex:1; min-width:0; }
.plan-task__title { padding:0; border:0; background:transparent; color:var(--home-ink); font:inherit; font-size:14.5px; font-weight:500; line-height:1.5; text-align:left; overflow-wrap:anywhere; cursor:pointer; }
.plan-task__title:hover { color:var(--home-link); }
.plan-task__meta,.plan-task__date { display:flex; flex-wrap:wrap; align-items:center; gap:2px 6px; margin:3px 0 0; font-size:12px; line-height:1.55; color:var(--home-muted); overflow-wrap:anywhere; }
.plan-task__meta span + span::before { content:'·'; margin-right:6px; opacity:.45; }
.plan-task__date.is-overdue { color:var(--color-danger); font-weight:500; }
.plan-task__actions { display:flex; flex-direction:column; align-items:flex-end; gap:4px; flex:none; }
.plan-task__today { min-height:28px; padding:0 8px; border:1px solid var(--home-edge); border-radius:999px; background:var(--color-surface); color:var(--home-ink); font:inherit; font-size:12px; cursor:pointer; transition:transform var(--motion-fast) var(--ease-spring), border-color 140ms ease, background-color 140ms ease; }
.plan-task__today:hover { border-color:var(--control-border-hover); }
.plan-task__today:active { transform:scale(.96); }
button:focus-visible { outline:2px solid var(--home-link); outline-offset:3px; }
button:disabled { opacity:.55; cursor:wait; }
@media(max-width:700px) { .plan-task__complete,.plan-task__more,.plan-task__today { min-width:44px; min-height:44px; } .plan-task__complete { width:44px; height:44px; border:0; position:relative; } .plan-task__complete::before { content:''; position:absolute; width:22px; height:22px; border:1.5px solid var(--control-border-hover); border-radius:50%; } }
</style>
