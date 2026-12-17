<script>
    import MeasurementChart from "../components/MeasurementChart.svelte"
    
    const types = [
        "water_level",
        "temperature"
    ]
</script>

<div style="display: flex; flex-wrap: wrap; gap: 1em;margin: 1em;justify-content: space-between;">
    {#each types as type (type)}
        <div style="flex-basis: 200px;">
        <MeasurementChart {type} />
        </div>
    {/each}
</div>
