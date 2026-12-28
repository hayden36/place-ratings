<script lang="ts">
    import type {PageProps} from "./$types"
    import PlaceBullet from "#lib/components/PlaceBullet.svelte";
    import {goto} from "$app/navigation";

    let {data}: PageProps = $props();
    let pageNumber = $derived(data.pageNumber)
</script>
<svelte:head>
    <title>All Places</title>
</svelte:head>
<h1>All places</h1>

<div style="display: grid; justify-content: center; gap:0.5rem; grid-template-columns: repeat(2, 40dvw); grid-template-rows: repeat(auto-fit, 1fr);">
    {#each data.places as place}
        <div style="border: 2px solid white;
        border-radius: 12px;
        display: flex;
        justify-content: center;
        flex-direction: column;
        padding: 1rem;">
            <PlaceBullet {place}/>
            <p>{place.num_visits} {place.num_visits != 1 ? "visits" : "visit"} </p>
        </div>
    {/each}
</div>
<button disabled="{pageNumber == 0}" onclick={() => goto(`?page=${pageNumber-1}`)}>Previous Page</button>
<button onclick={() => goto(`?page=${pageNumber+1}`)}>Next Page</button>
