package nominatim

type ApiResponse struct {
	Features []ApiFeature `json:"features"`
}

type ApiFeature struct {
	Properties Properties      `json:"properties"`
	Geometry   FeatureGeometry `json:"geometry"`
}

type Properties struct {
	PlaceID     int64       `json:"place_id"`
	OsmType     string      `json:"osm_type"`
	OsmID       int64       `json:"osm_id"`
	Type        string      `json:"type"`
	Name        string      `json:"name"`
	DisplayName string      `json:"display_name"`
	Address     AddressData `json:"address"`
}

type AddressData struct {
	Amenity     string `json:"amenity"`
	HouseNumber string `json:"house_number"`
	Road        string `json:"road"`
	Town        string `json:"town"`
	City        string `json:"city"`
	State       string `json:"state"`
	Country     string `json:"country"`
	Postcode    string `json:"postcode"`
}

type FeatureGeometry struct {
	Coordinates []float32 `json:"coordinates"`
}
