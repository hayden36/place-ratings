import type {PageServerLoad} from "./$types"
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {User} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({params, fetch}) => {
    let user = await fetch(API_HOST + "/users/" + params.id)
    let userJSON: User = await user.json()
    // @ts-ignore
    if (user.status != 200) {
        error(404, userJSON.error)
    }
    return {
        user: userJSON,
    };
}