<script>
    import Chart from "./components/Chart.svelte"
    import MeasurementChart from "./components/MeasurementChart.svelte"
    import Measurements from "./components/LiveMeasurements.svelte"
    import LiveMeasurements from "./components/LiveMeasurements.svelte"

</script>


<section class="center">
  <h1>Shrimp tank</h1>

  <nav>
    <a class="btn btn-warning" href="#">Home</a>
    <a class="btn btn-info" href="#">Charts</a>
    <a class="btn btn-primary" href="#">WATCH LIVE</a>
  </nav>
</section>

<section>
  <h3>Live Readings</h3>
  <LiveMeasurements />
</section>

<section>
    <div style="display: flex; flex-wrap: wrap; gap: 1em;margin: 1em;justify-content: space-between;">
    <div style="flex-basis: 200px;">
      <MeasurementChart type="water_level" />
    </div>
    <div style="flex-basis: 200px;">
      <MeasurementChart type="water_level" />
    </div>
    <div style="flex-basis: 200px;">
      <MeasurementChart type="water_level" />
    </div>
    <div style="flex-basis: 200px;">
      <MeasurementChart type="water_level" />
    </div>
  </div> 
</section>