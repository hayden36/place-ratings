<script lang="ts">
    import type {Visit} from "#lib/APITypes.d.ts";

    interface Props {
        visit: Visit;
        showsPlace: boolean;
    }

    let {visit, showsPlace = false}: Props = $props();

</script>
<p><a href={`/users/${visit.user_id}`}>{visit.username}</a>
    {#if showsPlace}
        visited <a href={`/places/${visit.feature_id}`}>{visit.name}</a>
    {/if}
    on {visit.visited_at.toString()}
    {#if visit.rating}
        | {"★".repeat(visit.rating)}
    {/if} | <a href={`/visits/${visit.visit_id}`}>View visit</a>
</p>
{#if visit.content != null && visit.content.trim() != ""}
    <p>{visit.content}</p>
{/if}
