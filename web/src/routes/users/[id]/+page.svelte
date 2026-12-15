<script lang="ts">
    import type {PageProps} from './$types';

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>{data.user.username}'s profile</title>
</svelte:head>
<h1>Visits by {data.user.username}</h1>
<ul>
    {#each data.visits as visit}
        <li>
            <a href={`/visits/${visit.visit_id}`}>{visit.name}</a> on {new Date(visit.visited_at).toDateString()}
        </li>
    {/each}
</ul>
