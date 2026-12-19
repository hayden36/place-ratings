<script lang="ts">
    import type {PageProps} from './$types';

    let {data}: PageProps = $props();

</script>
<svelte:head>
    <title>{data.visit.username}'s visit of {data.visit.name}</title>
</svelte:head>
<h2>Visit by {data.visit.username}</h2>
<a href={"/places/"+data.visit.feature_id}>{data.visit.name}</a>
<p>{data.visit.rating}/5 stars</p>
<p>Visited {new Date(data.visit.visited_at).toLocaleDateString()}</p>
<p>Review body: {data.visit.content}</p>
{#if data.username == data.visit.username}
    <form method="POST" action="?/deleteVisit">
        <button>Delete Visit</button>
    </form>
{/if}
