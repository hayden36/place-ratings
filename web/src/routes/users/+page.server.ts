import type {PageServerLoad} from "./$types"
import {API_HOST} from "$app/env/private";
import type {ApiError, User} from "#lib/APITypes.ts";
import {error} from "@sveltejs/kit";

export const load: PageServerLoad = async ({fetch}) => {
    const usersRequest = await fetch(API_HOST + "/users")

    if (!usersRequest.ok) {
        const err: ApiError = await usersRequest.json()
        error(usersRequest.status, err.error)
    }

    const users: User[] = await usersRequest.json()

    return {
        users: users
    }

};
