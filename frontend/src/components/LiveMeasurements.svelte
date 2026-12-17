<script>
    import * as api from '../api'

    let { updateEvery = 15*1000 } = $props()

    let measurements = $state([]);

    $effect(() => {
        let timeout

        async function getMeasurements() {
            const res = await api.get("/measurements/live")
            measurements = res.data.sort((a, b) => a.type.localeCompare(b.type)).map(m => format(m.value, m.type))
            timeout = setTimeout(getMeasurements, updateEvery)
        }

        getMeasurements()

        return () => {
            clearTimeout(timeout)
        }
    })

    function format(value, type) {
        switch (type) {
            case "water_level":
                return ["Water Level", `${value} in`]
            case "temperature":
                return ["Temperature", `${value} C (${cToF(value)} F)`]
            default:
                throw new Error(`Unknown type: ${type}`)
        }
    }

    function cToF(c) {
        return (c*1.8) + 32
    }
</script>

<table class="table" style="max-width: 400px;">
    <tbody>
        {#each measurements as [k, v] (k)}
            <tr>
                <td>{k}</td>
                <td>{v}</td>
            </tr>
        {/each}
    </tbody>
</table>
