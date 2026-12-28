import type {Actions, PageServerLoad} from './$types';
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {ApiError, Place, Visit} from "#lib/APITypes.ts";

export const load: PageServerLoad = async ({params, fetch}) => {
    const placeRequest = await fetch(API_HOST + "/places/" + params.id)
    if (!placeRequest.ok) {
        const apiErr: ApiError = await placeRequest.json()
        error(placeRequest.status, apiErr.error)
    }
    const placeJSON: Place = await placeRequest.json()

    const visitsRequest = await fetch(API_HOST + `/places/${params.id}/visits`)
    if (!visitsRequest.ok) {
        const apiErr: ApiError = await visitsRequest.json()
        error(visitsRequest.status, apiErr.error)
    }
    const visitsJSON: Visit[] = await visitsRequest.json()

    return {
        place: placeJSON,
        visits: visitsJSON
    };
};

export const actions = {
    newVisit: async ({request, fetch}) => {

        const formData = await request.formData()

        let featureId = formData.get("feature_id")?.toString();
        if (featureId == null) {
            return {success: false, error: "Invalid featureId."};
        }


        let rating = formData.get("rating")?.toString()

        let visit: Visit = {
            name: "", user_id: 0, username: "", visit_id: 0, // default as they dont matter
            content: formData.get("content")?.toString() ?? null,
            created_at: new Date(Date.now()),
            feature_id: featureId,
            rating: (rating == null || rating.trim() == "") ? null : Number(rating),
            visited_at: formData.get("visit_date")?.toString() ?? new Date(Date.now()).toDateString()
        }

        if (visit.rating && (visit.rating > 5 || visit.rating < 1)) {
            return {success: false, error: "Rating invalid."};
        }


        const newReviewRequest = await fetch(API_HOST + "/visits", {
            method: "POST",
            body: JSON.stringify(visit)
        })
        if (!newReviewRequest.ok) {
            let body = await newReviewRequest.json()
            return {success: false, error: body.error};
        }

        return {success: true}
    }
} satisfies Actions;
