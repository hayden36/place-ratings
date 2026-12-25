<script lang="ts">
    import type {PageProps} from "./$types"
    import PlaceBullet from "#lib/components/PlaceBullet.svelte";

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>All Places</title>
</svelte:head>
<h1>All places</h1>
<ul>
    {#each data.places as place}
        <li>
            <PlaceBullet {place}/>
            <p>{place.num_visits} {place.num_visits != 1 ? "visits" : "visit"} </p>
            <hr>
        </li>
    {/each}
</ul>
