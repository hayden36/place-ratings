<script lang="ts">
    import type {PageProps} from './$types';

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
            <p>
                <a href={`/visits/${visit.visit_id}`}>
                    Visit by {visit.username} for {visit.name}. Stars: {visit.rating}/5
                </a>
            </p>
            <p>{visit.content}</p>
        </li>
    {/each}
</ul>
<details>
    <summary>raw json</summary>
    <p>Review: {JSON.stringify(data.visits)}</p>
</details>