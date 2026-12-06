import type {PageServerLoad} from './$types';
import {error} from "@sveltejs/kit";
import {API_HOST} from "$app/env/private";
import type {Place} from "#lib/APITypes.d.ts";

export const load: PageServerLoad = async ({}) => {
    let place = await fetch(API_HOST + "/places")
    let placeJSON: Place[] = await place.json()
    // @ts-ignore
    if (place.status != 200) {
        error(404, placeJSON.error)
    }
    return {places: placeJSON};
};