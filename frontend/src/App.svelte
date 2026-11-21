<script>
    import Chart from "./components/Chart.svelte";

</script>


<section class="center">
  <h1>Shrimp tank</h1>

  <Chart 
  labels={['Red', 'Blue', 'Yellow', 'Green', 'Purple', 'Orange']}
  datasets={[{
        label: '# of Votes',
        data: [12, 19, 3, 5, 2, 3],
        borderWidth: 1
      }]} />
</section>
