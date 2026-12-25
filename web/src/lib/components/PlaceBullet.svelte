<script lang="ts">
    import type {Place} from "#lib/APITypes.d.ts";

    type Props = {
        place: Place
    }
    let {place}: Props = $props();

</script>
<div>
    <p>
        <a href={`/places/${place.feature_id}`}>
            {place.name}
        </a>
        <br>
    </p>
    <address>
        {place.address.house_number} {place.address.road}
        <br>{place.address.city || place.address.town}, {place.address.state}<br>
        {place.address.country}
    </address>
</div>
