<template>
  <UCard>
    <div class="flex flex-col gap-2">
      <div class="flex items-center justify-between gap-4">
        <h2 class="text-lg font-semibold">
          Audit Logs
        </h2>
        <div class="flex flex-wrap gap-2">
          <UDropdownMenu
            :items="actionItems"
            :content="{ align: 'end' }"
          >
            <UButton
              :label="selectedActions.length ? `Actions (${selectedActions.length})` : 'All actions'"
              color="neutral"
              variant="outline"
              trailing-icon="i-lucide-chevron-down"
            />
          </UDropdownMenu>
          <UDropdownMenu
            :items="actorTypeItems"
            :content="{ align: 'end' }"
          >
            <UButton
              :label="selectedActorTypes.length ? `Actor types (${selectedActorTypes.length})` : 'All actor types'"
              color="neutral"
              variant="outline"
              trailing-icon="i-lucide-chevron-down"
            />
          </UDropdownMenu>
        </div>
      </div>
      <LoadingTable
        v-if="loading && !data"
        :count="5"
      />
      <div
        v-if="error"
        class="flex flex-col items-start gap-3 py-2"
      >
        <p class="text-error text-sm">
          Unable to load audit logs.
        </p>
        <UButton
          color="neutral"
          variant="outline"
          @click="refresh"
        >
          Try again
        </UButton>
      </div>
      <template v-if="data">
        <UTable
          :columns="columns"
          :data="data?.data ?? []"
        />
        <div
          v-if="(data?.total_pages ?? 0) > 1"
          class="border-default flex justify-center border-t pt-4"
        >
          <UPagination
            v-model:page="page"
            variant="outline"
            active-variant="outline"
            class="[&_button]:cursor-pointer"
            :items-per-page="data?.limit || pageSize"
            :total="data?.total_rows ?? 0"
          />
        </div>
      </template>
    </div>
  </UCard>
</template>

<script setup lang="ts">
import { NuxtLink } from '#components'
import type { TableColumn } from '@nuxt/ui'
import { AuditAction, AuditActorType, listAuditLogs, type AuditLog, type DatabasePaginationGithubComHenrywhitaker3SpeedtestTrackerV2InternalAuditLog as Paginated } from '~/client'
import RelativeDate from '../RelativeDate.vue'
import { useRefreshAduitLog } from '~/events/audit'

const selectedActions = ref<AuditAction[]>([])
const selectedActorTypes = ref<AuditActorType[]>([])
const actionItems = computed(() => Object.values(AuditAction).map(action => ({
  label: action,
  type: 'checkbox' as const,
  checked: selectedActions.value.includes(action),
  onUpdateChecked(checked: boolean) {
    selectedActions.value = checked
      ? [...selectedActions.value, action]
      : selectedActions.value.filter(selected => selected !== action)
    page.value = 1
  },
  onSelect(event: Event) {
    event.preventDefault()
  }
})))

const actorTypeItems = computed(() => Object.values(AuditActorType).map(actorType => ({
  label: actorType,
  type: 'checkbox' as const,
  checked: selectedActorTypes.value.includes(actorType),
  onUpdateChecked(checked: boolean) {
    selectedActorTypes.value = checked
      ? [...selectedActorTypes.value, actorType]
      : selectedActorTypes.value.filter(selected => selected !== actorType)
    page.value = 1
  },
  onSelect(event: Event) {
    event.preventDefault()
  }
})))

const pageSize = 15
const page = ref(1)
const data = ref<Paginated>()
const loading = ref(true)
const error = ref(false)

let requestId = 0

const refresh = async () => {
  const currentRequest = ++requestId
  loading.value = true
  error.value = false
  try {
    const result = await listAuditLogs({
      query: {
        page: page.value,
        limit: pageSize,
        actions: selectedActions.value.length ? selectedActions.value : undefined,
        actor_types: selectedActorTypes.value.length ? selectedActorTypes.value : undefined
      },
      throwOnError: true
    })
    if (currentRequest === requestId) data.value = result.data
  } catch {
    if (currentRequest === requestId) error.value = true
  } finally {
    if (currentRequest === requestId) loading.value = false
  }
}

onMounted(refresh)
watch([page, selectedActions, selectedActorTypes], refresh)
useRefreshAduitLog().on(() => {
  void refresh()
})

const columns: TableColumn<AuditLog>[] = [
  {
    accessorKey: 'action',
    header: 'Action',
    cell: ({ row }) => row.original.action ?? '-'
  },
  {
    accessorKey: 'target',
    header: 'Target',
    cell: ({ row }) => {
      if (!row.original.target) {
        return '-'
      }
      switch (row.original.action) {
        case 'Create Token':
        case 'Delete Token':
          return row.original.target.name as string
        case 'Run Test':
          return h(NuxtLink, {
            to: `/results/${row.original.target.id}`,
            class: 'hover:text-primary inline-flex cursor-pointer items-center text-green-400 dark:text-green-600'
          }, () => row.original.target?.id as string)
      }
    }
  },
  {
    accessorKey: 'actor',
    header: 'Actor',
    cell: ({ row }) => row.original.actor || '-'
  },
  {
    accessorKey: 'actor_type',
    header: 'Actor Type',
    cell: ({ row }) => row.original.actor_type
      ? h(resolveComponent('UBadge'), { color: 'neutral', variant: 'outline' }, () => row.original.actor_type)
      : '-'
  },
  {
    accessorKey: 'created_at',
    header: 'Date',
    cell: ({ row }) => row.original.created_at ? h(RelativeDate, { date: new Date(row.original.created_at) }) : '-'
  }
]
</script>
