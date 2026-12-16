<script lang="ts">
    import type {PageProps} from './$types';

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
            <a href={`/visits/${visit.visit_id}`}>{visit.name} by {visit.username}</a>
        </li>
    {/each}
</ol>
