<script lang="ts">
    import type {PageProps} from './$types';

    let {data}: PageProps = $props();

</script>
<svelte:head>
    <title>{data.visit.username}'s visit of {data.visit.name}</title>
</svelte:head>


<h2>Visit by {data.visit.username}</h2>
<p>Visit for
    <a href={"/places/"+data.visit.feature_id}>{data.visit.name}</a>
    on {new Date(data.visit.visited_at).toLocaleDateString()}
</p>
{#if data.visit.rating}
    <p>{data.visit.rating}/5 stars</p>
{/if}
{#if data.visit.content && data.visit.content.trim() != ""}
    <p>Visit body: {data.visit.content}</p>
{/if}

{#if data.username == data.visit.username}
    <form method="POST" action="?/deleteVisit">
        <button>Delete Visit</button>
    </form>
{/if}
