<script lang="ts">
    import type {PageProps} from './$types';
    import {page} from "$app/state"
    import PlaceBullet from "#lib/components/PlaceBullet.svelte";

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>Search results for {page.url.searchParams.get("q")}</title>
</svelte:head>

<h1>Search results for {page.url.searchParams.get("q")}</h1>
{#await data.places}
    <p style="font-style: italic">Loading places...</p>
{:then places}
    {#if places.length == 0}
        <p style="font-style: italic">No results.</p>
    {:else}
        <p style="font-style: italic">{places.length} results</p>
        <ol>
            {#each places as feature}
                <li>
                    <PlaceBullet place={feature}></PlaceBullet>
                </li>
            {/each}
        </ol>
    {/if}
{:catch error}
    <p>Error loading places: {error.message}</p>
{/await}
