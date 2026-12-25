import type {PageServerLoad} from './$types';
import {API_HOST} from "$app/env/private"
import type {Place, Visit} from "#lib/APITypes";

export const load: PageServerLoad = async ({fetch}) => {
    let visitsRequest = await fetch(API_HOST + "/visits")
    let placesRequest = await fetch(API_HOST + "/places?sort=num_ratings")
    const visits: Visit[] = await visitsRequest.json()
    const places: Place[] = await placesRequest.json()
    // TOOD: check for errors
    return {
        visits: visits,
        places: places
    }

};
