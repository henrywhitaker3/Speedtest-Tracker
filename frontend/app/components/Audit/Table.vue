<template>
  <UCard>
    <div class="flex flex-col gap-2">
      <h2 class="text-lg font-semibold">
        Audit Logs
      </h2>
      <LoadingTable
        v-if="loading"
        :count="5"
      />
      <div
        v-else-if="error"
        class="flex flex-col items-start gap-3 py-2"
      >
        <p class="text-error">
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
      <template v-else>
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
import type { TableColumn } from '@nuxt/ui'
import { listAuditLogs, type AuditLog, type DatabasePaginationGithubComHenrywhitaker3SpeedtestTrackerV2InternalAuditLog as Paginated } from '~/client'
import RelativeDate from '../RelativeDate.vue'

const pageSize = 15
const page = ref(1)
const data = ref<Paginated>()
const loading = ref(true)
const error = ref(false)

const refresh = async () => {
  loading.value = true
  error.value = false
  try {
    const result = await listAuditLogs({ query: { page: page.value, limit: pageSize }, throwOnError: true })
    data.value = result.data
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

onMounted(refresh)
watch(page, refresh)

const columns: TableColumn<AuditLog>[] = [
  { accessorKey: 'action', header: 'Action', cell: ({ row }) => row.original.action ?? '-' },
  { accessorKey: 'actor', header: 'Actor', cell: ({ row }) => row.original.actor || '-' },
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
