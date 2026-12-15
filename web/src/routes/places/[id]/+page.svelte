<script lang="ts">
    import type {PageProps} from './$types';
    import {Map, Marker, setWorkerUrl} from 'maplibre-gl';
    import 'maplibre-gl/dist/maplibre-gl.css';
    import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';


    setWorkerUrl(workerUrl);

    let {data, form}: PageProps = $props();
    $effect(() => {
            // @ts-ignore
            const map = new Map({
                container: "map",
                style: "https://tiles.openfreemap.org/styles/bright",
                center: [data.place.lon, data.place.lat],
                zoom: 13,
                interactive: false
            });
            new Marker()
                .setLngLat([data.place.lon, data.place.lat])
                .addTo(map);
        }
    );
</script>
<svelte:head>
    <title>{data.place.name} Reviews</title>
</svelte:head>
<h1>{data.place.name}</h1>
<h2>{data.place.display_name}</h2>
<hr>
<noscript>
    <p>Enable JavaScript to view the map.</p>
</noscript>
<div id="map" style="height: 400px"></div>
<h2>Reviews</h2>
<button command="show-modal" commandfor="addReviewDialog">Add Review</button>
{#if form?.success == false}
    <p class="alert-box--error">Error: {(form ?? "Uncaught error")?.error}</p>
{/if}


<dialog id="addReviewDialog">
    <form method="POST" action="?/newVisit">
        <input name="feature_id" type="hidden" readonly value={data.place.feature_id}>
        <label>
            Date
            <!--            are we serious?? -->
            <input name="review_date" type="date" required value={new Date(Date.now()).toISOString().split("T")[0]}>
            <input name="review_time" type="time" required value={new Date(Date.now()).toISOString().split("T")[1]}>
        </label>
        <br>
        <label>
            Stars
            <input name="rating" type="number" step="0.5" min="1" max="10" value="null">
        </label>
        <br>
        <label>
            Review text
            <textarea name="content" maxlength="500"></textarea>
        </label>
        <br>
        <button>Post</button>
    </form>
    <button commandfor="addReviewDialog" command="close">Close</button>
</dialog>
{#if data.reviews == null || data.reviews.length == 0 }
    <p>No reviews</p>
{:else}
    <p>{data.reviews.length} review(s)</p>
{/if}
<ul>
    {#each data.reviews as review}
        <li>
            <p>
                <a href={`../visits/${review.visit_id}`}>Visit by {review.username} {#if review.rating} {review.rating}/5 stars{/if}</a>
                <br>
                {review.content}
            </p>
        </li>
    {/each}
</ul>