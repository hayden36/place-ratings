import type {PageServerLoad} from './$types';
import {API_HOST} from "$app/env/private";
import {error} from "@sveltejs/kit";
import type {ApiError, Place} from "#lib/APITypes.ts";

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

    if (!placesRequest.ok) {
        const err: ApiError = await placesRequest.json()
        error(placesRequest.status, err.error)
    }
    const placeJSON: Place[] = await placesRequest.json()


    return {
        places: placeJSON,
        pageNumber
    };
};
