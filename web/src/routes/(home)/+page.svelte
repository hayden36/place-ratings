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
<ol style="display: grid; justify-content: center; gap:0.5rem; grid-template-columns: repeat(2, 40dvw); grid-template-rows: repeat(auto-fit, 1fr);">
    {#each data.places as place}
        <li style="border: 2px solid white;
        border-radius: 12px;
        display: flex;
        justify-content: center;
        flex-direction: column;
        padding: 1rem;">
            <PlaceBullet {place}/>
            <p>{place.num_visits} {place.num_visits != 1 ? "visits" : "visit"} </p>
        </li>
    {/each}
</ol>
