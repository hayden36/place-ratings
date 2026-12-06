<script lang="ts">
    import type {PageProps} from './$types';

    let {data}: PageProps = $props();
</script>
<svelte:head>
    <title>{data.visit.username}'s visit of {data.place.name}</title>
</svelte:head>
<h2>Visit by {data.visit.username}</h2>
<a href={"/places/"+data.visit.feature_id}>{data.place.name}</a>
<p>{data.visit.rating}/5 stars</p>
<p>Visited {new Date(data.visit.visited_at).toLocaleDateString()}</p>
<p>Review body: {data.visit.content}</p>
{#if data.username == data.visit.username}
    <button>Delete visit</button>
{/if}


<details>
    <summary>raw json</summary>
    <p>Visit: {JSON.stringify(data.visit)}</p>
</details>