import type {PageServerLoad} from './$types';
import { redirect} from "@sveltejs/kit";

export const load: PageServerLoad = async ({cookies}) => {
    let authCookie = cookies.get("session")
    if (authCookie == null) {
        redirect(307, "/account")
    }
    // let verifyRequest = await fetch("http://dev-01.hc.internal:8080/users/verify", {
    //     body: JSON.stringify(authCookie),
    //     method: "POST"
    // })
};