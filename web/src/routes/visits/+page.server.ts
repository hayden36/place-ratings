import type {PageServerLoad} from "./$types"
import {API_HOST} from "$app/env/private";
import type {Visit} from "#lib/APITypes.d.ts";
import {error} from "@sveltejs/kit";

export const load: PageServerLoad = async ({cookies}) => {

    let authCookie = cookies.get("session") ?? null
    const visitsRequest = await fetch(API_HOST + "/visits", {
        headers: {
            'Cookie': `session=${authCookie}`
        }
    })
    const visits: Visit[] = await visitsRequest.json()

    if (!visitsRequest.ok) {
        error(visitsRequest.status, visits.error)
    }
    // TOOD: check for errors
    return {
        visits: visits
    }

};
