import type {PageServerLoad} from "./$types"
import {API_HOST} from "$app/env/private";
import type {Visit} from "#lib/APITypes.d.ts";
import {error} from "@sveltejs/kit";

export const load: PageServerLoad = async ({fetch}) => {

    const visitsRequest = await fetch(API_HOST + "/visits")
    const visits: Visit[]  = await visitsRequest.json()

    if (!visitsRequest.ok) {
        error(visitsRequest.status, visits.error)
    }
    // TOOD: check for errors
    return {
        visits: visits
    }

};
