<template>
  <NuxtLink
    :to="provider.url"
    rel="noopener noreferrer"
    target="_blank"
    class="hover:text-primary inline-flex cursor-pointer items-center text-green-400 dark:text-green-600"
  >
    {{ provider.label }}
  </NuxtLink>
</template>

<script setup lang="ts">
const props = defineProps<{
  provider?: string
}>()
const provider = computed(() => {
  return useProvider(props.provider)
})
</script>
