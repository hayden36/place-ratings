<script lang="ts">
    import type {PageProps} from './$types';
    import {Map, Marker, setWorkerUrl} from 'maplibre-gl';
    import 'maplibre-gl/dist/maplibre-gl.css';
    import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';
    import VisitBullet from "#lib/components/VisitBullet.svelte";

    setWorkerUrl(workerUrl);
    let {data, form}: PageProps = $props();
    $effect(() => {
            const map = new Map({
                container: "map",
                style: "https://tiles.openfreemap.org/styles/bright",
                center: [data.place.lon, data.place.lat],
                zoom: 14,
                interactive: true,
                minZoom: 8,
            });
            new Marker()
                .setLngLat([data.place.lon, data.place.lat])
                .addTo(map);
        return () => map.remove();
        }
    );
    let placeAddressString = `${data.place.address.house_number} ${data.place.address.road}, ${data.place.address.town || data.place.address.city}, ${data.place.address.state}, ${data.place.address.postcode}`
</script>

<dialog id="addReviewDialog">
    <form method="POST" action="?/newVisit">
        <input name="feature_id" type="hidden" readonly value={data.place.feature_id}>
        <label>
            Date
            <!--            are we serious?? -->
            <input name="visit_date" type="date" required value={new Date(Date.now()).toISOString().split("T")[0]}>
        </label>
        <br>
        <label>
            Stars
            <input name="rating" type="number" step="0.5" min="1" max="10" value="null">
        </label>
        <br>
        <label>
            Visit text
            <textarea name="content" maxlength="500"></textarea>
        </label>
        <br>
        <button>Post</button>
    </form>
    <button commandfor="addReviewDialog" command="close">Close</button>
</dialog>


<svelte:head>
    <title>{data.place.name} visits</title>
</svelte:head>
<h1>{data.place.name}</h1>
<h2>{placeAddressString}</h2>
<p>{data.visits.length} reviews | Average rating: {data.place.avg_rating}/5</p>
<hr>
<noscript>
    <p>Enable JavaScript to view the map.</p>
</noscript>
<div id="map" style="height: 400px; margin: 0 2rem 0 2rem;"></div>
<h2>Visits</h2>
<button command="show-modal" commandfor="addReviewDialog">Add Visit</button>
{#if form?.success == false}
    <p class="alert-box--error">Error: {(form ?? "Uncaught error")?.error}</p>
{/if}


{#if data.visits == null || data.visits.length == 0 }
    <p>No visits</p>
{:else}
    <p>{data.visits.length} visit(s)</p>
{/if}
<ul>
    {#each data.visits as visit}
        <li>
            <VisitBullet {visit} showsPlace={false}/>
            <hr>
        </li>
    {/each}
</ul>
