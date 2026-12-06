<script lang="ts">
    import type {PageProps} from './$types';
    import {Map, setWorkerUrl, Marker} from 'maplibre-gl';
    import 'maplibre-gl/dist/maplibre-gl.css';
    import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';


    setWorkerUrl(workerUrl);

    let {data}: PageProps = $props();
    $effect(() => {
            // @ts-ignore
            const map = new Map({
                container: "map",
                style: "https://tiles.openfreemap.org/styles/bright",
                center: [data.place.lon, data.place.lat],
                zoom: 13,
                interactive: false
            });
            const marker = new Marker()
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

<dialog id="addReviewDialog">
    <form method="POST" action={`/places/${data.place.osm_type}${data.place.osm_id}?/newReview`}>
        <input name="feature_id" type="hidden" readonly value={data.place.feature_id}>
        <label>
            Date
            <!--            are we serious?? -->
            <input name="review_date" type="date" value={new Date(Date.now()).toISOString().split("T")[0]}>
        </label>
        <br>
        <label>
            Stars
            <input name="stars" type="number" step="1" min="1" max="5">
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
                <a href={`../visits/${review.visit_id}`}>Visit by {review.username}, {review.rating}
                    stars</a>
                <br>
                {review.content}
            </p>
        </li>
    {/each}
</ul>
<hr>
<details>
    <summary>raw json</summary>
    <p>Place: {JSON.stringify(data.place)}</p>
    <p>Reviews: {JSON.stringify(data.reviews)}</p>
</details>
