import type {PageServerLoad} from './$types';
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {Place} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({fetch}) => {
    let placesRequest = await fetch(API_HOST + "/places")
    let placeJSON: Place[] = await placesRequest.json()
    // @ts-ignore
    if (!placesRequest.ok) {
        error(placesRequest.status, placeJSON.error)
    }
    return {places: placeJSON};
};
