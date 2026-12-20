<template>
  <NuxtLink
    v-if="props.provider"
    :to="url(props.provider)"
    rel="noopener noreferrer"
    target="_blank"
    class="hover:text-primary inline-flex cursor-pointer items-center text-green-400 dark:text-green-600"
  >
    {{ label(props.provider) }}
  </NuxtLink>
  <span v-else>-</span>
</template>

<script setup lang="ts">
import type { ConfigHistoricalWeatherProvider } from '~/client'

const props = defineProps<{
  provider?: ConfigHistoricalWeatherProvider
}>()

const label = (prov: ConfigHistoricalWeatherProvider) => {
  switch (prov) {
    case 'apifreaks':
      return 'API Freaks'
  }
}

const url = (prov: ConfigHistoricalWeatherProvider) => {
  switch (prov) {
    case 'apifreaks':
      return 'https://apifreaks.com/api/historical-weather'
  }
}
</script>
