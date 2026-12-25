<script lang="ts">
    import type {Visit} from "#lib/APITypes.d.ts";

    interface Props {
        visit: Visit;
        showsPlace: boolean;
    }

    let {visit, showsPlace = false}: Props = $props();

</script>
<p>Visit by <a href={`/users/${visit.user_id}`}>{visit.username}</a>
    {#if showsPlace}
        for <a href={`/places/${visit.feature_id}`}>{visit.name}</a>
    {/if}
    on {visit.visited_at.toString()} |
    {#if visit.rating}
        {"★".repeat(visit.rating)}
    {/if}
</p>
<p>{visit.content}</p>
