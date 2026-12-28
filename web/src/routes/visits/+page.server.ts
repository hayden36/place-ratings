import type {PageServerLoad} from "./$types"
import {API_HOST} from "$app/env/private";
import type {ApiError, Visit} from "#lib/APITypes.ts";
import {error} from "@sveltejs/kit";

export const load: PageServerLoad = async ({fetch}) => {

    const visitsRequest = await fetch(API_HOST + "/visits")
    if (!visitsRequest.ok) {
        const err: ApiError = await visitsRequest.json()
        error(visitsRequest.status, err.error)
    }
    const visits: Visit[] = await visitsRequest.json()

    return {
        visits: visits
    }

};
