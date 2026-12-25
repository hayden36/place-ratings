import type {PageServerLoad} from './$types';
import {API_HOST} from "$app/env/private";

export const load: PageServerLoad = async ({url, fetch}) => {
    const q = url.searchParams.get('q') ?? '';
    const searchPlaceRequest = fetch(`${API_HOST}/places/search?q=${encodeURIComponent(q)}`)
        .then((res) => res.json());

    return {
        places: searchPlaceRequest
    };
};
