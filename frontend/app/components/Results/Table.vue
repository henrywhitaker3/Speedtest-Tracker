<template>
  <ResultsTableFilters :table="table" />
  <UCard>
    <LoadingTable
      v-if="!data"
      :count="5"
    />
    <div
      v-else
      class="flex flex-col gap-2"
    >
      <UTable
        ref="table"
        v-model:pagination="pagination"
        v-model:column-visibility="visible"
        :columns="columns"
        :data="data.data ?? []"
      />
      <div
        v-if="(data?.total_pages ?? 0) > 1"
        class="border-default flex justify-center border-t pt-4"
      >
        <UPagination
          variant="outline"
          active-variant="outline"
          class="[&_button]:cursor-pointer"
          :page="page"
          :items-per-page="table?.tableApi?.getState().pagination.pageSize || 15"
          :total="data.total_rows"
          @update:page="(p: number) => {
            table?.tableApi?.setPageIndex(p)
            page = p
          }"
        />
      </div>
    </div>
  </UCard>
</template>

<script setup lang="ts">
import { PulseLoader } from 'vue-spinner'
import { useRefreshData } from '~/events/speedtest'
import type { TableColumn } from '@nuxt/ui'
import RelativeDate from '../RelativeDate.vue'
import RowActions from './RowActions.vue'
import { listResults, type DatabasePaginationGithubComHenrywhitaker3SpeedtestTrackerV2InternalApiSpeedtestResult as Paginated, type SpeedtestResult } from '~/client'
import { useLocalStorage } from '@vueuse/core'
import ProviderLink from '../ProviderLink.vue'

const data = ref<Paginated>()
const route = useRoute()
const router = useRouter()

const page = computed({
  get: () => {
    const queryPage = Array.isArray(route.query.page) ? route.query.page[0] : route.query.page
    const parsedPage = Number(queryPage)

    return Number.isSafeInteger(parsedPage) && parsedPage > 0 ? parsedPage : 1
  },
  set: (value: number) => {
    if (value === page.value) {
      return
    }

    void router.replace({
      query: {
        ...route.query,
        page: value === 1 ? undefined : String(value)
      }
    })
  }
})

const pagination = ref({
  pageIndex: data.value?.page ?? 1,
  pageSize: data.value?.limit ?? 15
})

const refresh = async () => {
  const results = await listResults({
    query: {
      page: page.value,
      limit: pagination.value.pageSize
    }
  })
  data.value = results.data
  if (results.data?.page) {
    page.value = results.data.page
  }
  pagination.value.pageIndex = page.value
  pagination.value.pageSize = data.value?.limit || 15
}

onMounted(async () => {
  await refresh()
})

watch(page, () => {
  void refresh()
})

const { on } = useRefreshData()
on(() => {
  void refresh()
})

const visible = useLocalStorage(
  'results:columns',
  {
    ping: true,
    packetLoss: false,
    jitter: false,
    download: true,
    upload: true,
    created_at: true,
    error: false,
    server_id: false,
    server_host: false,
    provider: false
  },
  {
    mergeDefaults: true
  }
)

const table = ref()
const columns: TableColumn<SpeedtestResult>[] = [
  {
    accessorKey: 'ping',
    header: 'Ping',
    cell: ({ row }) => {
      if (!row.original.complete) {
        return h(PulseLoader, {
          color: '#E6ECF4',
          size: '0.4rem'
        })
      }

      if (row.original.error) {
        return '-'
      }

      return row.getValue('ping') + ' ms'
    }
  },
  {
    accessorKey: 'raw',
    header: 'Packet Loss',
    id: 'packetLoss',
    cell: ({ row }) => {
      if (!row.original.raw) {
        return '-'
      }
      return row.original.raw.packetLoss ?? '-'
    }
  },
  {
    accessorKey: 'raw',
    header: 'Jitter',
    id: 'jitter',
    cell: ({ row }) => {
      if (!row.original.raw) {
        return '-'
      }
      if (row.original.raw.ping) {
        return row.original.raw.ping.jitter + ' ms'
      }
      return '-'
    }
  },
  {
    accessorKey: 'download',
    header: 'Download',
    cell: ({ row }) => {
      if (!row.original.complete) {
        return h(PulseLoader, {
          color: '#E6ECF4',
          size: '0.4rem'
        })
      }

      if (row.original.error) {
        return '-'
      }

      const fmt = useSpeedFormat(row.getValue('download'))
      return `${fmt.value} ${fmt.unit}`
    }
  },
  {
    accessorKey: 'upload',
    header: 'Upload',
    cell: ({ row }) => {
      if (!row.original.complete) {
        return h(PulseLoader, {
          color: '#E6ECF4',
          size: '0.4rem'
        })
      }

      if (row.original.error) {
        return '-'
      }

      const fmt = useSpeedFormat(row.getValue('upload'))
      return `${fmt.value} ${fmt.unit}`
    }
  },
  {
    accessorKey: 'created_at',
    header: 'Date',
    cell: ({ row }) => {
      return h(RelativeDate, {
        date: new Date(row.getValue('created_at'))
      })
    }
  },
  {
    accessorKey: 'error',
    header: 'Error',
    cell: ({ row }) => {
      if (!row.original.error) {
        return '-'
      }
      return row.original.error.replace('run speedtest: ', '')
    }
  },
  {
    accessorKey: 'server_id',
    header: 'Server ID',
    cell: ({ row }) => {
      return row.original.server_id ?? '-'
    }
  },
  {
    accessorKey: 'server_host',
    header: 'Server Host',
    cell: ({ row }) => {
      return row.original.server_host ?? '-'
    }
  },
  {
    accessorKey: 'raw',
    header: 'Provider',
    id: 'provider',
    cell: ({ row }) => {
      const provider = row.original.raw?.provider
      if (!provider && (!row.original.complete || row.original.error)) {
        return '-'
      }
      return h(ProviderLink, { provider: provider || 'ookla-cli' })
    }
  },
  {
    accessorKey: 'id',
    header: '',
    enableHiding: false,
    cell: ({ row }) => {
      return h(
        RowActions,
        { id: row.getValue<string>('id') }
      )
    }
  }
]
</script>
