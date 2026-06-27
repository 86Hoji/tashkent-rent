package main

type Property struct {
	ID            int      `json:"id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	PropertyType  string   `json:"property_type"`
	Price         int      `json:"price"`
	Rooms         int      `json:"rooms"`
	DistrictName  string   `json:"district_name"`
	NearMetro     bool     `json:"near_metro"`
	Renovation    string   `json:"renovation"`
	AreaSqm       float64  `json:"area_sqm"`
	Floor         *int     `json:"floor"`
	TotalFloors   *int     `json:"total_floors"`
	LandAreaSotka *float64 `json:"land_area_sotka"`
	OwnerName     string   `json:"owner_name"`
	OwnerPhone    string   `json:"owner_phone"`
}
