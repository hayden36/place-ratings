<script lang="ts">
    import type {Place} from "#lib/APITypes.d.ts";
    import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';
    import {AttributionControl, Map, Marker, setWorkerUrl} from "maplibre-gl";
    import 'maplibre-gl/dist/maplibre-gl.css';

    type Props = {
        place: Place
    }
    let {place}: Props = $props();
    let container: HTMLDivElement

    setWorkerUrl(workerUrl);
    $effect(() => {
            const map = new Map({
                container: container,
                attributionControl: false,
                style: "https://tiles.openfreemap.org/styles/bright",
                center: [place.lon, place.lat],
                zoom: 14,
                interactive: false,
            })
                .addControl(new AttributionControl({compact: true}), 'bottom-right');

            new Marker()
                .setLngLat([place.lon, place.lat])
                .addTo(map);
            return () => map.remove();
        }
    );

</script>


<div bind:this={container} style="height: 250px; width: 100%"></div>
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
