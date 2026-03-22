import { computed } from 'vue'

/**
 * 任务详情抽屉：阶段与展示逻辑（开发型）
 * @param {{ task: Object, mode: string }} props - task 与 mode
 * @returns 阶段布尔值 + 是否显示概览区三张卡片
 */
export function useTaskDrawerPhase(props) {
  const isDevPlanned = computed(() => props.mode === 'dev' && props.task?.status === 'planned')
  const isDevReview = computed(() => props.mode === 'dev' && props.task?.status === 'review')
  const isDevDoing = computed(() => props.mode === 'dev' && props.task?.status === 'doing')
  const isDevDone = computed(() => props.mode === 'dev' && props.task?.status === 'done')

  /** 概览区（任务概览里的原始需求/当前任务、子任务分析、阶段）是否展示 */
  const showSummaryCards = computed(
    () => !isDevPlanned.value && !isDevReview.value && !isDevDoing.value && !isDevDone.value
  )

  return { isDevPlanned, isDevReview, isDevDoing, isDevDone, showSummaryCards }
}
