<script>
    import * as api from '../api'   
    import Chart from './Chart.svelte';

    let { type, start = null, end = null } = $props()


    let req = $derived( api.get("/measurements", { type, start, end, per_page: 50 }) )

    function typeToOpts(type) {
        switch (type) {
            case "water_level":
                return { label: "Water Level", ylabel: "inches" }
            case "temperature":
                // TODO: convert to F
                return { label: "Temperature", ylabel: "°C" }
        }
    }

    function plotData(res, type) {
        const data = res.data.map(({ time, value }) => ({x: new Date(time).getTime(), y: value}))
        const { label, ylabel } = typeToOpts(type)
        return {
            type: 'line',
            datasets: [{
                label,
                data,
            }],
            options: {
                scales: {
                    y: {
                        title: {
                            text: ylabel,
                            display: true
                        }
                    },
                    x: {
                        type: 'timeseries',
                        time: {
                            unit: 'week'
                        }
                    }
                }
            }
        }
    }
</script>

{#await req}
    <span>chart loading...</span>
{:then res} 
    <Chart {...plotData(res, type)} />
{/await}
