<script lang="ts">
    import type {PageProps} from './$types';
    import {page} from "$app/state"
    import PlaceBullet from "#lib/components/PlaceBullet.svelte";

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>Search results for {page.url.searchParams.get("q")}</title>
</svelte:head>

<h1>Search places</h1>
{#if data.places.features.length == 0}
    <p>No results found.</p>
{/if}
{#if data.places.features.length > 0}
    <p class="italic">{data.places.features.length} result(s)</p>
    <ol>
        {#each data.places.features as place}
            <PlaceBullet place={place.properties}></PlaceBullet>
        {/each}
    </ol>
{/if}
