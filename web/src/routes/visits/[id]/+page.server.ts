import type {PageServerLoad} from "./$types"
import {type Actions, error, redirect} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {Visit} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({cookies, params, fetch}) => {
    let visitRequest = await fetch(API_HOST + "/visits/" + params.id)
    let visitJSON: Visit = await visitRequest.json()

    if (!visitRequest.status) {
        error(visitRequest.status, visitJSON.error)
    }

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