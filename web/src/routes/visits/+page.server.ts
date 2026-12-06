import type {PageServerLoad} from "./$types"
import {API_HOST} from "$app/env/private";
import {error} from "@sveltejs/kit";
import type {Visit} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({}) => {

    try {
        const getVisitsRequest = await fetch(API_HOST + "/visits")
        const visits: Visit[] = await getVisitsRequest.json()
        // TOOD: check for errors
        return {
            visits: visits
        }
    } catch (_e: any) {
        let e: Error = _e
        if (e.message == "fetch failed") {
            error(500, "Failed to contact API. Try again later.")
        }
    }


};
