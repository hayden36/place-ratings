<script lang="ts">
    import type {PageProps} from './$types';
    import VisitBullet from "#lib/components/VisitBullet.svelte";
    import PlaceBullet from "#lib/components/PlaceBullet.svelte";

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>Home</title>
</svelte:head>
<h1>Home Page</h1>
<h2>Recent Visits</h2>
<ol>
    {#each data.visits as visit}
        <li>
            <VisitBullet {visit} showsPlace/>
            <hr>
        </li>
    {/each}
</ol>
<h2>Top Visited Places</h2>
<ol>
    {#each data.places as place}
        <li>
            <PlaceBullet {place}/>
            <p>{place.num_visits} {place.num_visits != 1 ? "visits" :"visit"} </p>
            <hr>
        </li>
    {/each}
</ol>
