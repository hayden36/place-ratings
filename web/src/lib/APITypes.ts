export interface Place {
    num_visits: number;
    place_id: number;
    osm_type: string;
    osm_id: number;
    type: string;
    name: string;
    display_name: string;
    address: PlaceAddress;
    created_at: Date;
    lat: number;
    lon: number;
    feature_id: string;
    avg_rating: number;
}

type PlaceAddress = {
    house_number: string;
    road: string;
    town: string;
    city: string;
    state: string;
    postcode: string;
    country: string;
}

export interface ApiError {
    error: string
}

export interface Visit {
    visit_id: number;
    user_id: number;
    rating: number | null;
    content: string | null;
    name: string
    created_at: Date;
    visited_at: string;
    username: string;
    feature_id: string;
}

export interface User {
    user_id: number;
    username: string;
    avg_rating: number;
    num_ratings: number;
}
