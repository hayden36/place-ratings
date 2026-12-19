<script lang="ts">
    import type {PageProps} from './$types';

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>{data.user.username}'s profile</title>
</svelte:head>
<h1>{data.user.username}'s profile</h1>
<h2>User Stats</h2>
<p>Average rating: {data.user.avg_rating}</p>
<h2>Visits by {data.user.username}</h2>
<ul>
    {#each data.visits as visit}
        <li>
            <a href={`/visits/${visit.visit_id}`}>{visit.name}</a> on {new Date(visit.visited_at).toDateString()}
        </li>
    {/each}
</ul>
