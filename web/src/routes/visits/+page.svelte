<script lang="ts">
    import type {PageProps} from './$types';
    import VisitBullet from "#lib/components/VisitBullet.svelte";

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>All Visits</title>
</svelte:head>
<h1>Visits</h1>
<h2>All visits</h2>
<ul>
    {#each data.visits as visit}
        <li>
            <VisitBullet {visit} showsPlace={true}/>
            <hr>
        </li>
    {/each}
</ul>
