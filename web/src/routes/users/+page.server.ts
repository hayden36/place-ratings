import type {PageServerLoad} from "./$types"
import {API_HOST} from "$app/env/private";
import {error} from "@sveltejs/kit";
import type {User} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({}) => {
    let users: User[] = []
    try {
        const getUsersRequest = await fetch(API_HOST + "/users")
        users = await getUsersRequest.json()
    } catch (_e: any) {
        let e: Error = _e
        if (e.message == "fetch failed") {
            error(500, "Failed to contact API. Try again later.")
        } else {
            error(500, "API error: "+e.stack)
        }
    }
    return {
        users: users
    }

};
