import type {PageServerLoad} from "./$types"
import {API_HOST} from "$app/env/private";
import type {User} from "#lib/APITypes.d.ts";
import {error} from "@sveltejs/kit";

export const load: PageServerLoad = async ({cookies}) => {

    const authCookie = cookies.get("session") ?? null
    const usersRequest = await fetch(API_HOST + "/users", {
        headers: {
            "Cookie": `session=${authCookie}`
        }
    })
    const users: User[] = await usersRequest.json()
    if (!usersRequest.ok) {
        error(usersRequest.status, users.error)
    }

    return {
        users: users
    }

};
