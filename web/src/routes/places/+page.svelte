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
    <PlaceBullet place={place}></PlaceBullet>
{/each}

</ul>