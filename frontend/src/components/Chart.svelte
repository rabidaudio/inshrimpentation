<script>
import { onMount } from 'svelte'
import Chart from 'chart.js/auto'
import autocolors from 'chartjs-plugin-autocolors'
import 'chartjs-adapter-moment'
import { deepmerge } from "deepmerge-ts"

import { Colors, SansFontFamily, getNextThemeColor } from '../theme'

Chart.defaults.font.family = SansFontFamily

let { type, datasets, labels=[], options = {} } = $props()

let ctx

const defaultOptions = {
    animations: false,
    interaction: false,
    hover: false,
    events: [],
    plugins: {
      tooltop: {
        enabled: false,
      },
      decimation: {
        enabled: true
      },
      autocolors: {
        mode: 'dataset',
        customize() {
          const color = getNextThemeColor()
          return {
            background: color,
            border: color
          }
        },
      },
    },
}

let chartOpts = $derived(
  {
    plugins: [autocolors],
    type,
    data: {
      labels,
      datasets,
    },
    options: deepmerge(defaultOptions, options)
  }
)

onMount(() => {
    const chart = new Chart(ctx, chartOpts)
})
</script>

<style>
    .chart {
        background-color: white;
    }
</style>

<div class="chart">
    <canvas bind:this={ctx}></canvas>
</div>
