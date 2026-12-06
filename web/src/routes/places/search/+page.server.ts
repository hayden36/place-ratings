import type {PageServerLoad} from './$types';
import {API_HOST} from "$app/env/private";
import {error} from "@sveltejs/kit";

export const load: PageServerLoad = async ({url, fetch}) => {
    let searchPlaceRequest;
    let searchRequestJSON;
    try {
        searchPlaceRequest = await fetch(API_HOST + "/places/search?q=" + url.searchParams.get("q"))
        searchRequestJSON = await searchPlaceRequest.json()

        if (searchPlaceRequest.status != 200) {
            return {
                error: searchRequestJSON.error
            }
        }
    } catch (_e: any) {
        let e: Error = _e
        if (e instanceof TypeError) {
            if (e.message == "fetch failed") {
                error(500, "Failed to connect to API. Try again later.")
            }
        }
    }

    return {
        places: searchRequestJSON
    };
};
