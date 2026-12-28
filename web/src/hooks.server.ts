import {error, redirect} from '@sveltejs/kit';
import type {Handle, HandleFetch} from '@sveltejs/kit/hooks';
import {API_HOST} from "$app/env/private"

const PUBLIC_ROUTES = new Set(['/', '/account']);

export const handle: Handle = async ({event, resolve}) => {

    let authCookie = event.cookies.get("session") ?? null
    try {
        const userInfoRequest = await event.fetch(API_HOST + "/me", {
            headers: {cookie: `session=${authCookie}`}
        })
        const userInfoJSON = await userInfoRequest.json()

        if (!userInfoRequest.ok) {
            authCookie = null
            event.locals.user = null
            event.cookies.delete("session")
        } else {
            event.locals.user = userInfoJSON
        }
    } catch (e) {
        error(503, "Unable to connect to backend.")
    }
    if (!authCookie && !PUBLIC_ROUTES.has(event.route.id ?? '')) {
        redirect(303, '/account');
    }

    return resolve(event);
};
export const handleFetch: HandleFetch = async ({event, request, fetch}) => {
    if (request.url.startsWith(API_HOST + '/')) {
        const session = event.cookies.get('session');
        if (session) {
            request.headers.set('cookie', `session=${session}`);
        }
    }

    return fetch(request);
};
