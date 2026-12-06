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
    newReview: async ({request, cookies}) => {
        let authCookie = cookies.get("session")
        const formData = await request.formData()

        let visit: Visit = {
            content: formData.get("content")?.toString() ?? null,
            created_at: new Date(Date.now()),
            feature_id: formData.get("feature_id").toString(),
            rating: Number(formData.get("stars")) ?? null,
            visited_at: new Date(Date.parse(formData.get("review_date")?.toString() ?? Date.now().toString()))
        }

        const newReviewRequest = await fetch(API_HOST + "/visits", {
            method: "POST",
            body: JSON.stringify(visit),
            headers: {
                'Cookie': `session=${authCookie}`
            }
        })
        // console.info(newReviewRequest)
    }
} satisfies Actions;

export const csr = true
