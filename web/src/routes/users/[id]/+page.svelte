<script lang="ts">
    import type {PageProps} from './$types';
    import VisitBullet from "#lib/components/VisitBullet.svelte";

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>{data.user.username}'s profile</title>
</svelte:head>
<h1>{data.user.username}'s profile</h1>
<h2>User Stats</h2>
<p>Average rating: {data.user.avg_rating}</p>
<p>Number of ratings: {data.user.num_ratings}</p>
<h2>Visits by {data.user.username}</h2>
<ul>
    {#each data.visits as visit}
        <li>
            <VisitBullet {visit} showsPlace/>
            <hr>
        </li>
    {/each}
</ul>
