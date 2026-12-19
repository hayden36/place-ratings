import type {Actions, PageServerLoad} from './$types';
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {Place, Visit} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({params, fetch}) => {
    const placeRequest = await fetch(API_HOST + "/places/" + params.id)
    const placeJSON: Place[] = await placeRequest.json()
    if (!placeRequest.ok) {
        error(placeRequest.status, placeJSON.error)
    }

    const visitsRequest = await fetch(API_HOST + `/places/${params.id}/visits`)
    const visitsJSON: Visit[] = await visitsRequest.json()
    if (!visitsRequest.ok) {
        error(visitsRequest.status, visitsJSON.error)
    }

    return {
        place: placeJSON,
        visits: visitsJSON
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
            visited_at: formData.get("visit_date")?.toString()
        }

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
