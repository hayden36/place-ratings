import type {PageServerLoad} from './$types';
import {API_HOST} from "$app/env/private"
import type {ApiError, Place, Visit} from "#lib/APITypes.ts";
import {error} from "@sveltejs/kit";

export const load: PageServerLoad = async ({fetch}) => {
    let visitsRequest = await fetch(API_HOST + "/visits")
    if (!visitsRequest.ok) {
        const err: ApiError = await visitsRequest.json()
        error(visitsRequest.status, err.error)
    }
    const visits: Visit[] = await visitsRequest.json()

    let placesRequest = await fetch(API_HOST + "/places?sort=num_ratings")
    if (!placesRequest.ok) {
        const err: ApiError = await placesRequest.json()
        error(placesRequest.status, err.error)
    }
    const places: Place[] = await placesRequest.json()
    return {
        visits: visits,
        places: places
    }

};
