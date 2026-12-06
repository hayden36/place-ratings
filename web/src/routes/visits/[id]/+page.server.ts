import type {PageServerLoad} from "./$types"
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {Place, Visit} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({cookies, params, fetch}) => {
    let visit = await fetch(API_HOST + "/visits/" + params.id)
    let visitJSON: Visit = await visit.json()

    if (visit.status != 200) {
        error(404, visitJSON.error)
    }
    let place = await fetch(API_HOST + "/places/" + visitJSON.feature_id)
    let placeJSON: Place = await place.json()


    return {
        visit: visitJSON,
        place: placeJSON,
        username: cookies.get("user_info")
    };
}