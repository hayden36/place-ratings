import {error, redirect} from '@sveltejs/kit';
import type {Handle} from '@sveltejs/kit/hooks';
import {API_HOST} from "$app/env/private"

const PUBLIC_ROUTES = new Set(['/', '/account']);

export const handle: Handle = async ({event, resolve}) => {

    let authCookie = event.cookies.get("session") ?? null
    try {
        const userInfoRequest = await fetch(API_HOST + "/me", {
            method: "GET",
            headers: {
                'Cookie': `session=${authCookie}`
            }
        })
        const userInfoJSON = await userInfoRequest.json()

        if (!userInfoRequest.ok) {
            authCookie = null
            event.locals.user = null
            event.cookies.delete("session")
        } else {
           event.locals.user =  userInfoJSON
        }
    } catch (e) {
        error(503, "Unable to connect to backend.")
    }
    // else {
    //     event.locals.user = await userInfoRequest.json()
    // }
    // if ((!event.locals.user && !authCookie) && !PUBLIC_ROUTES.has(event.route.id ?? '')) {
    if (!authCookie && !PUBLIC_ROUTES.has(event.route.id ?? '')) {
        redirect(303, '/account');
    }

    return resolve(event);
};