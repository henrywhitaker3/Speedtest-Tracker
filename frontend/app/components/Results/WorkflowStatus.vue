<template>
  <UCard>
    <template #header>
      <div class="flex items-center justify-between gap-4">
        <h2 class="text-lg font-semibold">
          Timeline
        </h2>
        <UDropdownMenu
          :items="settingsItems"
          :content="{ align: 'end' }"
        >
          <UButton
            aria-label="Timeline settings"
            color="neutral"
            variant="outline"
            icon="i-lucide-settings-2"
            trailing-icon="i-lucide-chevron-down"
          />
        </UDropdownMenu>
      </div>
    </template>

    <UTimeline
      :model-value="currentStep"
      :items="timeline"
    />
  </UCard>
</template>

<script setup lang="ts">
import type { TimelineItem } from '@nuxt/ui'
import { useLocalStorage } from '@vueuse/core'
import type { SpeedtestResult, SpeedtestWorkflowStatus, SpeedtestWorkflowStep, WorkflowStepStatus } from '~/client'

const props = defineProps<{
  result: SpeedtestResult
  status: SpeedtestWorkflowStatus
}>()

const buildTimeline = (): TimelineItem[] => {
  const out: TimelineItem[] = []
  props.status.steps?.forEach((s) => {
    if (s.name && showStep(s)) {
      out.push(buildTimelineItem(s))
    }
  })
  return out
}

const { formatDatetime } = useDate()

const buildTimelineItem = (step: SpeedtestWorkflowStep): TimelineItem => {
  let desc = description(step.name)
  if (step.error) {
    desc += `: ${step.error}`
  }
  let date = new Date(step.started_at as string)
  if (step.status == 'skipped') {
    date = new Date(step.completed_at as string)
  }
  let icon = stepIcon(step.status)
  let stepClass = stepIndicatorClass(step.status)
  if (step.name === 'run test' && (props.result.complete && props.result.error)) {
    icon = failedIcon
    stepClass = failedClass
  }
  return {
    title: prettyName(step.name),
    date: formatDatetime(date),
    icon: icon,
    description: desc,
    ui: {
      indicator: stepClass
    }
  }
}

const showSkippedSteps = useLocalStorage('speedtest-tracker:show-skipped-workflow', false)
const settingsItems = computed(() => [{
  label: 'Show skipped steps',
  type: 'checkbox' as const,
  checked: showSkippedSteps.value,
  onUpdateChecked(checked: boolean) {
    showSkippedSteps.value = checked
  },
  onSelect(event: Event) {
    event.preventDefault()
  }
}])

const showStep = (step: SpeedtestWorkflowStep): boolean => {
  switch (step.name) {
    case 'notify':
    case 'should store weather data':
      return false
  }

  if (showSkippedSteps.value === false && step.status === 'skipped') {
    return false
  }

  return true
}

const prettyName = (name?: string) => {
  switch (name) {
    case 'pre-run notifications':
      return 'Send Pre-run Notifications'
    case 'run test':
      return 'Run Test'
    case 'store result':
      return 'Store Result'
    case 'post-run notifications':
      return 'Send Post-run Notifications'
    case 'pick server':
      return 'Pick Server'
    case 'store weather data':
      return 'Store Weather Data'
    default:
      return name
  }
}

const description = (name?: string) => {
  switch (name) {
    case 'pre-run notifications':
      return 'Send configured pre-run notifications'
    case 'run test':
      return 'Run the speedtest'
    case 'store result':
      return 'Store the speedtest results'
    case 'post-run notifications':
      return 'Send configured post-run notifications'
    case 'pick server':
      return 'Choose which server the speedtest is run against'
    case 'store weather data':
      return 'Get and store weather data from an external provider'
    default:
      return undefined
  }
}

const failedIcon = 'i-fluent-mdl2-error'

const stepIcon = (status?: WorkflowStepStatus): string | undefined => {
  switch (status) {
    case 'pending':
      return 'i-lucide-hourglass'
    case 'running':
      return 'i-codicon-session-in-progress'
    case 'completed':
      return 'i-akar-icons-check'
    case 'failed':
      return failedIcon
    case 'skipped':
      return 'i-codicon-skip'
    default:
      return undefined
  }
}

const failedClass = 'bg-error text-inverted group-data-[state=active]:bg-error/90 group-data-[state=completed]:bg-error/90'

const stepIndicatorClass = (status?: WorkflowStepStatus): string => {
  switch (status) {
    case 'completed':
      return 'bg-success text-inverted group-data-[state=active]:bg-success/80 group-data-[state=completed]:bg-success/80'
    case 'running':
      return 'bg-primary text-inverted group-data-[state=active]:bg-info group-data-[state=completed]:bg-info'
    case 'failed':
      return failedClass
    case 'skipped':
      return 'bg-muted group-data-[state=active]:bg-muted group-data-[state=completed]:bg-muted group-data-[state=completed]:text-muted'
    default:
      return 'bg-elevated text-muted'
  }
}

const currentStep = computed(() => {
  const steps = (props.status.steps ?? [])
    .filter(step => step.name && showStep(step))

  if (steps.length && steps.every(step => step.status === 'completed' || step.status === 'skipped' || step.status == 'failed')) {
    return steps.length
  }

  return steps.reduce((currentStep, step, index) => {
    return step.status === 'running' || step.status === 'completed' ? index : currentStep
  }, -1)
})

const timeline = computed(buildTimeline)
</script>
