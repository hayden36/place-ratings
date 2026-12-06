<script lang="ts">
    import type {Place} from "#lib/APITypes.d.ts";

    type Props = {
        place: Place
    }
    let {place}: Props = $props();
</script>
<li>
    <p>
        <a href={`/places/${place.osm_type.toString().charAt(0).toUpperCase()}${place.osm_id}`}>
            {place.name}
        </a>
        <br>

    </p>
    <address>
        {place.address.house_number} {place.address.road}, {place.address.city || place.address.town} {place.address.state}, {place.address.postcode} {place.address.country}
    </address>
</li>