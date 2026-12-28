<template>
  <UCard class="w-full">
    <div class="mb-6 flex items-start justify-between gap-4">
      <div>
        <h2 class="text-lg font-semibold">
          Ping
        </h2>
      </div>
    </div>

    <UChart
      class="h-64 w-full"
      :definition="definition"
      :ui="{ center: 'pointer-events-none' }"
      :height="256"
      aria-label="Ping over time"
      aria-description="A line graph showing ping results in milliseconds."
    >
      <template #center>
        <ResultsWeatherOverlay
          v-if="showWeather"
          :data="data"
          :time-domain="timeDomain"
        />
      </template>
      <template #tooltip="{ title, rows, primaryPoint }">
        <p
          v-if="title"
          class="text-muted mb-1 text-xs"
        >
          {{ title }}
        </p>
        <div
          v-for="row in rows"
          :key="row.label"
          class="flex items-center gap-2 text-sm"
        >
          <span
            class="size-2 rounded-full"
            :style="{ backgroundColor: row.color }"
          />
          <span class="text-muted">{{ row.label }}</span>
          <span class="ml-auto font-medium">{{ formatPing(Number(row.value)) }}</span>
        </div>
        <ResultsWeatherTooltip
          :data="data"
          :time="primaryPoint?.xValue"
        />
      </template>
    </UChart>
  </UCard>
</template>

<script setup lang="ts">
import { defineChart, lineY } from '@tanstack/charts'
import { crosshair } from '@tanstack/charts/crosshair'
import { d3Curve } from '@tanstack/charts/d3/shape'
import { scaleLinear } from '@tanstack/charts/scales/linear'
import type { SpeedtestStat } from '~/client'
import { scaleTime } from 'd3-scale'
import { curveMonotoneX } from 'd3-shape'

const props = defineProps<{
  data: SpeedtestStat[]
  showWeather: boolean
  timeDomain?: readonly [Date, Date]
}>()

const chartData = computed(() => {
  return props.data.flatMap((sample) => {
    if (!sample.created_at) {
      return []
    }

    const createdAt = new Date(sample.created_at)

    if (Number.isNaN(createdAt.getTime())) {
      return []
    }

    return [{ created_at: createdAt, ping: sample.ping ?? 0 }]
  })
})

const formatPing = (value: number) => `${value} ms`

const { formatTimestamp } = useDate()

const definition = computed(() => {
  return defineChart({
    marks: [
      lineY(chartData.value, {
        x: 'created_at',
        y: 'ping',
        points: false,
        curve: d3Curve(curveMonotoneX),
        stroke: 'var(--ui-primary)',
        strokeWidth: 2
      }),
      crosshair({ x: true, y: false })
    ],
    scales: {
      x: {
        scale: props.timeDomain ? scaleTime().domain(props.timeDomain) : scaleTime,
        axis: {
          label: 'Time',
          ticks: { format: formatTimestamp }
        }
      },
      y: {
        scale: scaleLinear,
        nice: true,
        grid: true,
        axis: {
          label: 'Ping',
          ticks: { format: formatPing }
        }
      }
    },
    focus: 'group-x',
    maxFocusDistance: Number.POSITIVE_INFINITY
  })
})
</script>
