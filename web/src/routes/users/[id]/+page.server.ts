import type {PageServerLoad} from "./$types"
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {User, Visit} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({params, fetch}) => {
    let user = await fetch(API_HOST + "/users/" + params.id)
    let visits = await fetch(API_HOST + "/users/" + params.id + "/visits")
    let userJSON: User = await user.json()
    let visitsJSON: Visit[] = await visits.json()

    if (user.status != 200) {
        error(user.status, userJSON.error)
    }
    if (visits.status != 200) {
        error(visits.status, visitsJSON.error)
    }

    return {
        user: userJSON,
        visits: visitsJSON,
    };
}