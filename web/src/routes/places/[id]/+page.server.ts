import type {Actions, PageServerLoad} from './$types';
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {Place, Visit} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({params, fetch}) => {

    const placeRequest = await fetch(API_HOST + "/places/" + params.id)
    if (placeRequest.status != 200) {
        error(404, "Invalid feature ID.")
    }
    let placeJSON: Place
    let reviewsJSON: Visit[]
    try {
        placeJSON = await placeRequest.json()
        const reviewRequest = await fetch(API_HOST + `/places/${params.id}/visits`)
        reviewsJSON = await reviewRequest.json()
    } catch (_e: any) {
        const e: Error = _e
        error(500, e.stack)
    }

    return {
        place: placeJSON,
        reviews: reviewsJSON
    };
};

export const actions = {
    newVisit: async ({request, cookies}) => {

        let authCookie = cookies.get("session")
        const formData = await request.formData()

        let featureId = formData.get("feature_id")?.toString();
        if (featureId == null) {
            return {success: false, error: "Invalid featureId."};
        }


        let rating = formData.get("rating")?.toString()

        let visit: Visit = {
            content: formData.get("content")?.toString() ?? null,
            created_at: new Date(Date.now()),
            feature_id: featureId,
            rating: (rating == null || rating.trim() == "") ? null : Number(rating),
            visited_at: new Date(Date.parse(formData.get("review_date")?.toString() ?? Date.now().toString()))
        }

        console.log(visit.visited_at)

        if (visit.rating && (visit.rating > 5 || visit.rating < 1)) {
            return {success: false, error: "Rating invalid."};
        }


        const newReviewRequest = await fetch(API_HOST + "/visits", {
            method: "POST",
            body: JSON.stringify(visit),
            headers: {
                'Cookie': `session=${authCookie}`
            }
        })
        if (!newReviewRequest.ok) {
            let body = await newReviewRequest.json()
            return {success: false, error: body.error};
        }

        return {success: true}
        // console.info(newReviewRequest)
    }
} satisfies Actions;

export const csr = true
