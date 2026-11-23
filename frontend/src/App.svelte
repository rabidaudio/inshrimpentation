<script>
    import Chart from "./components/Chart.svelte";
    import MeasurementChart from "./components/MeasurementChart.svelte";

</script>


<section class="center">
  <h1>Shrimp tank</h1>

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