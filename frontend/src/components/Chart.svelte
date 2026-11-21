<script>
import { onMount } from 'svelte'
import Chart from 'chart.js/auto'
import autocolors from 'chartjs-plugin-autocolors'
import { deepmerge } from "deepmerge-ts"

import { Colors, SansFontFamily } from '../theme'

Chart.defaults.font.family = SansFontFamily

let { datasets, labels=[], options = {} } = $props()

let ctx

const defaultOptions = {
    plugins: {
      autocolors: {
        mode: 'dataset',
        customize() {
          return {
            background: Colors,
            border: 'rgba(0,0,0,0)'
          }
        },
      },
    },
}

onMount(() => {
    const chart = new Chart(ctx, {
    plugins: [autocolors],
    type: 'bar',
    data: {
      labels,
      datasets,
    },
    options: deepmerge(defaultOptions, options)
  })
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
