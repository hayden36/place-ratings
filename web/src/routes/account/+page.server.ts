import type {Actions} from './$types';
import {redirect} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private"

export const actions = {
    login: async ({cookies, request, fetch}) => {
        const form = await request.formData()
        const username = form.get("username") || ""
        const password = form.get("password")
        const cfTurnstileResponse = form.get("cf-turnstile-response")

        const loginRequest = await fetch(API_HOST + "/users/login", {
            method: "POST",
            body: JSON.stringify({username, password, "turnstile_response": cfTurnstileResponse}),
            headers: {
                "Content-Type": "application/json"
            }
        })
        const loginRequestData = await loginRequest.json()


        if (!loginRequest.ok) {
            return {success: false, error: loginRequestData.error};
        }


        cookies.set("session", loginRequestData.session_id, {
            path: "/",
            secure: false,
            httpOnly: true,
            sameSite: false,
            expires: new Date(Date.parse(loginRequestData.expires_at))
        })
        cookies.set("user_info", username.toString(), {
            path: "/",
            secure: false,
            httpOnly: true,
            sameSite: false,
            expires: new Date(Date.parse(loginRequestData.expires_at))
        })
        redirect(303, "/")

    },
    register: async ({request, fetch}) => {
        try {
            let form = await request.formData()
            let username = form.get("username")
            let password = form.get("password")
            let cfTurnstileResponse = form.get("cf-turnstile-response")

            let loginRequest = await fetch(API_HOST + "/users/register", {
                method: "POST",
                body: JSON.stringify({username, password, "turnstile_response": cfTurnstileResponse}),
                headers: {
                    "Content-Type": "application/json"
                }
            })

            if (!loginRequest.ok) {
                if (loginRequest.status == 401) {
                    return {success: false, error: "Failed Turnstile challenge"};
                }
                return {success: false, error: "Unknown error"}
            }
        } catch (e: any) {
            console.log(e)
            return {success: false, error: (e as Error).message};
        }
        return {success: true, error: null}
    },
    logout: async ({cookies, fetch, locals}) => {
        let req = await fetch(API_HOST + "/users/logout", {
            method: "POST"
        })
        if (req.ok) {
            cookies.delete("session")
            cookies.delete("user_info")
            locals.user = null
        }

        // redirect(303, "/")

    },
} satisfies Actions;
