import type {PageServerLoad} from "./$types"
import {type Actions, error, redirect} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {ApiError, Visit} from "#lib/APITypes.ts";

export const load: PageServerLoad = async ({cookies, params, fetch}) => {
    let visitRequest = await fetch(API_HOST + "/visits/" + params.id)
    if (!visitRequest.ok) {
        const err: ApiError = await visitRequest.json()
        error(visitRequest.status, err.error)
    }
    let visitJSON: Visit = await visitRequest.json()

    return {
        visit: visitJSON,
        username: cookies.get("user_info")
    };
}
export const actions = {
    deleteVisit: async ({fetch, params}) => {
        const deleteRequest = await fetch(`${API_HOST}/visits/${params.id}`, {
            method: "DELETE"
        })

        // todo: else branch
        if (deleteRequest.ok) {
            redirect(303, "/visits")
        }

    }
} satisfies Actions;
