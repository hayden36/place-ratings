import type {Actions} from './$types';
import {redirect} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private"

export const actions = {
    login: async ({cookies, request}) => {
        let loginRequest;
        let form = await request.formData()
        let username = form.get("username") || ""
        let password = form.get("password")
        let cfTurnstileResponse = form.get("cf-turnstile-response")

        try {
            loginRequest = await fetch(API_HOST + "/users/login", {
                method: "POST",
                body: JSON.stringify({username,password, "turnstile_response": cfTurnstileResponse}),
                credentials: "include",
                headers: {
                    "Content-Type": "application/json"
                }
            })
        } catch (_e: any) {
            let e: Error = _e
            console.log(e)
            if (e.message == "fetch failed") {
                return {success: false, error: "Failed to connect to API."};
            }
            return {success: false, error: (e as Error).message};
        }
        if (!loginRequest.ok) {
            if (loginRequest.status == 404) {
                return {success: false, error: "Invalid credentials"};
            }
            if (loginRequest.status == 401) {
                return {success: false, error: "Failed Turnstile challenge"};
            }
            return {success: false, error: "Unknown error"}
        }
        const loginRequestData = await loginRequest.json()
        cookies.set("session", loginRequestData.Value, {
            path: "/",
            secure: false,
            httpOnly: true,
            sameSite: false,
            expires: new Date(Date.parse(loginRequestData.Expires))
        })
        cookies.set("user_info", username.toString(), {
            path: "/",
            secure: false,
            httpOnly: true,
            sameSite: false,
            expires: new Date(Date.parse(loginRequestData.Expires))
        })
        redirect(303, "/")

    },
    register: async ({ request}) => {
        try {
            let form = await request.formData()
            let username = form.get("username")
            let password = form.get("password")
            let cfTurnstileResponse = form.get("cf-turnstile-response")

            let loginRequest = await fetch(API_HOST + "/users/register", {
                method: "POST",
                body: JSON.stringify({username,password, "turnstile_response": cfTurnstileResponse}),
                credentials: "include",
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
    }
} satisfies Actions;

export const csr = true