<script lang="ts">
    import type {PageProps} from './$types';
    import {Map as MapLibreMap, Marker, setWorkerUrl} from 'maplibre-gl';
    import 'maplibre-gl/dist/maplibre-gl.css';
    import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';
    import VisitBullet from "#lib/components/VisitBullet.svelte";
    import type {User} from "#lib/APITypes.ts";

    setWorkerUrl(workerUrl);
    let {data, form}: PageProps = $props();
    $effect(() => {
            const map = new MapLibreMap({
                container: "map",
                style: "https://tiles.openfreemap.org/styles/positron",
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

    let usersWhoVisited: User[] = $derived([
        ...new Map(
            data.visits.map((visit) => [
                visit.user_id,
                {
                    user_id: visit.user_id,
                    username: visit.username,
                    avg_rating: 0,
                    num_ratings: 0
                }
            ])
        ).values()
    ]);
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
<address>
    {data.place.address.house_number} {data.place.address.road}
    <br>{data.place.address.city || data.place.address.town}, {data.place.address.state}<br>
    {data.place.address.country}
</address>
<p>{data.visits.length} reviews | Average rating: {data.place.avg_rating}/5</p>
<hr>

<noscript>
    <p>Enable JavaScript to view the map.</p>
</noscript>
<div id="map" style="height: 400px; margin: 0 2rem 0 2rem;"></div>

<h3>Visited by</h3>
{#if usersWhoVisited.length > 0}
    <ul>
        {#each usersWhoVisited as user}
            <li><a href={"/users/"+user.user_id}>{user.username}</a></li>
        {/each}
    </ul>
{:else}
    <p>No one has visited this place.</p>
{/if}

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
