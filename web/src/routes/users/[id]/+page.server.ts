import type {PageServerLoad} from "./$types"
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {ApiError, User, Visit} from "#lib/APITypes.ts";

export const load: PageServerLoad = async ({params, fetch}) => {
    let userRequest = await fetch(API_HOST + "/users/" + params.id)
    if (!userRequest.ok) {
        const err: ApiError = await userRequest.json()
        error(userRequest.status, err.error)
    }
    let userJSON: User = await userRequest.json()

    let visitsRequest = await fetch(API_HOST + "/users/" + params.id + "/visits")
    if (!userRequest.ok) {
        const err: ApiError = await userRequest.json()
        error(userRequest.status, err.error)
    }
    let visitsJSON: Visit[] = await visitsRequest.json()

    return {
        user: userJSON,
        visits: visitsJSON,
    };
}
