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
import type { ConfigWeatherProvider } from '~/client'

const props = defineProps<{
  provider?: ConfigWeatherProvider
}>()

const label = (prov: ConfigWeatherProvider) => {
  switch (prov) {
    case 'openweathermap':
      return 'OpenWeatherMap'
  }
}

const url = (prov: ConfigWeatherProvider) => {
  switch (prov) {
    case 'openweathermap':
      return 'https://openweathermap.org/api/current?collection=current_forecast'
  }
}
</script>
