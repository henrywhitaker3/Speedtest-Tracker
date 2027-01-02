<template>
  <UCard>
    <template #header>
      <h2 class="text-lg font-semibold">
        Speedtest
      </h2>
    </template>

    <dl class="grid gap-x-8 gap-y-5 text-sm sm:grid-cols-2">
      <div>
        <dt class="text-muted text-sm">
          Schedule
        </dt>
        <dd class="mt-1 font-mono text-sm">
          {{ configStore.config?.schedule ?? 'Not configured' }}
        </dd>
      </div>
      <div>
        <dt class="text-muted text-sm">
          Provider
        </dt>
        <dd class="mt-1 font-medium">
          <ProviderLink />
        </dd>
      </div>
      <div>
        <dt class="text-muted text-sm">
          Server ID
        </dt>
        <dd class="mt-1 font-medium">
          {{ serverIds }}
        </dd>
      </div>
      <div>
        <dt class="text-muted text-sm">
          Blocked Server ID
        </dt>
        <dd class="mt-1 font-medium">
          {{ blockedServerIds }}
        </dd>
      </div>
      <template v-if="configStore.config?.provider === 'ookla-native'">
        <div>
          <dt class="text-muted text-sm">
            Ping mode
          </dt>
          <dd class="mt-1">
            <UBadge
              color="neutral"
              variant="outline"
            >
              {{ configStore.config?.native?.ping_mode ?? '-' }}
            </UBadge>
          </dd>
        </div>
        <div>
          <dt class="text-muted text-sm">
            Test mode
          </dt>
          <dd class="mt-1">
            <UBadge
              color="neutral"
              variant="outline"
            >
              {{ configStore.config?.native?.test_mode ?? '-' }}
            </UBadge>
          </dd>
        </div>
        <div>
          <dt class="text-muted text-sm">
            Max connections
          </dt>
          <dd class="mt-1 font-mono text-sm">
            {{ configStore.config?.native?.max_connections ?? '-' }}
          </dd>
        </div>
        <div>
          <dt class="text-muted flex items-center gap-1 text-sm">
            Protocol auto-fallback
            <UTooltip text="Retries ping, download, or upload with an alternative protocol if the configured protocol fails or a measurement is unavailable.">
              <button
                type="button"
                aria-label="About protocol auto-fallback"
                class="inline-flex"
              >
                <UIcon
                  name="i-lucide-info"
                  class="size-4"
                />
              </button>
            </UTooltip>
          </dt>
          <dd class="mt-1 text-sm">
            {{ autoFallbackString }}
          </dd>
        </div>
      </template>
    </dl>
  </UCard>

  <UCard v-if="configStore.weatherEnabled()">
    <template #header>
      <h2 class="text-lg font-semibold">
        Weather
      </h2>
    </template>

    <dl class="grid gap-x-8 gap-y-5 text-sm sm:grid-cols-2">
      <div>
        <dt class="text-muted text-sm">
          Provider
        </dt>
        <dd class="mt-1 font-medium">
          <WeatherProviderLink :provider="configStore.config?.weather?.provider" />
        </dd>
      </div>
      <div v-if="configStore.config?.weather?.historical?.enabled">
        <dt class="text-muted text-sm">
          Historical provider
        </dt>
        <dd class="mt-1 font-medium">
          <HistoricalWeatherProviderLink :provider="configStore.config?.weather?.historical?.provider" />
        </dd>
      </div>
      <div>
        <dt class="text-muted text-sm">
          Latitude
        </dt>
        <dd class="mt-1 font-medium">
          {{ configStore.config?.weather?.latitude ?? '-' }}
        </dd>
      </div>
      <div>
        <dt class="text-muted text-sm">
          Longitude
        </dt>
        <dd class="mt-1 font-medium">
          {{ configStore.config?.weather?.longitude ?? '-' }}
        </dd>
      </div>
    </dl>
  </UCard>

  <UCard v-if="configStore.authEnabled()">
    <template #header>
      <h2 class="text-lg font-semibold">
        Authentication
      </h2>
    </template>

    <dl class="grid gap-x-8 gap-y-5 text-sm sm:grid-cols-2">
      <div>
        <dt class="text-muted text-sm">
          Status
        </dt>
        <dd class="mt-1 font-medium">
          {{ configStore.config?.auth?.enabled ? 'Enabled' : 'Disabled' }}
        </dd>
      </div>
      <div>
        <dt class="text-muted text-sm">
          Admin group
        </dt>
        <dd class="mt-1 font-medium">
          {{ configStore.config?.auth?.admin_group ?? 'Not configured' }}
        </dd>
      </div>
    </dl>
  </UCard>
</template>

<script setup lang="ts">
const configStore = useConfigStore()

const serverIds = computed(() => {
  const serverIds = configStore.config?.server_id
  return serverIds?.length ? serverIds.join(', ') : '-'
})

const blockedServerIds = computed(() => {
  const ids = configStore.config?.blocked_server_id
  return ids?.length ? ids.join(', ') : '-'
})

const autoFallbackString = computed(() => {
  const autoFallback = configStore.config?.native?.auto_fallback
  if (autoFallback === undefined) {
    return '-'
  }
  if (autoFallback === true) {
    return 'Enabled'
  }
  return 'Disabled'
})
</script>
