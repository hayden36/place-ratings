import type {PageServerLoad} from './$types';
import {API_HOST} from "$app/env/private"
import type {Visit} from "#lib/APITypes";

export const load: PageServerLoad = async ({cookies}) => {
let visitsRequest = await fetch(API_HOST+"/visits")
    const visits: Visit[] = await visitsRequest.json()
    // TOOD: check for errors
    return {
        visits: visits
    }

};