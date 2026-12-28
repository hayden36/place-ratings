import type {PageServerLoad} from './$types';
import {API_HOST} from "$app/env/private";
import {error} from "@sveltejs/kit";
import type {Place} from "#lib/APITypes";

export const load: PageServerLoad = async ({fetch, url}) => {
    let pageNumber = Number(url.searchParams.get("page")) ?? 0
    if (pageNumber < 1) pageNumber = 0
    const limit = url.searchParams.get("limit") ?? 10
    const offset = Number(limit) * Number(pageNumber)
    const sortMethod = url.searchParams.get("sort") ?? "name"

    const apiUrl = new URL(API_HOST + "/places")
    apiUrl.searchParams.append("limit", limit.toString())
    apiUrl.searchParams.append("offset", offset.toString())
    apiUrl.searchParams.append("sort", sortMethod.toString())
    const placesRequest = await fetch(apiUrl)

    const placeJSON: Place[] = await placesRequest.json()
    if (!placesRequest.ok) {
        error(placesRequest.status, placeJSON.error)
    }
    return {
        places: placeJSON,
        pageNumber
    };
};
