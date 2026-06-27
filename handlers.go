package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func getPropertiesHandler(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT p.id, p.title, p.description, p.property_type, p.price, p.rooms,
		       d.name, p.near_metro, p.renovation, p.area_sqm,
		       p.floor, p.total_floors, p.land_area_sotka,
		       o.name, o.phone
		FROM properties p
		JOIN districts d ON p.district_id = d.id
		JOIN owners o ON p.owner_id = o.id
		WHERE 1=1
	`
	args := []interface{}{}
	argNum := 1

	priceMax := r.URL.Query().Get("price_max")
	if priceMax != "" {
		query += fmt.Sprintf(" AND p.price <= $%d", argNum)
		args = append(args, priceMax)
		argNum++
	}

	rooms := r.URL.Query().Get("rooms")
	if rooms != "" {
		query += fmt.Sprintf(" AND p.rooms = $%d", argNum)
		args = append(args, rooms)
		argNum++
	}

	districtID := r.URL.Query().Get("district_id")
	if districtID != "" {
		query += fmt.Sprintf(" AND p.district_id = $%d", argNum)
		args = append(args, districtID)
		argNum++
	}

	propertyType := r.URL.Query().Get("property_type")
	if propertyType != "" {
		query += fmt.Sprintf(" AND p.property_type = $%d", argNum)
		args = append(args, propertyType)
		argNum++
	}

	renovation := r.URL.Query().Get("renovation")
	if renovation != "" {
		query += fmt.Sprintf(" AND p.renovation = $%d", argNum)
		args = append(args, renovation)
		argNum++
	}

	nearMetro := r.URL.Query().Get("near_metro")
	if nearMetro != "" {
		b, err := strconv.ParseBool(nearMetro)
		if err == nil {
			query += fmt.Sprintf(" AND p.near_metro = $%d", argNum)
			args = append(args, b)
			argNum++
		}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, "Ошибка запроса к базе: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var properties []Property
	for rows.Next() {
		var p Property
		err := rows.Scan(
			&p.ID, &p.Title, &p.Description, &p.PropertyType, &p.Price, &p.Rooms,
			&p.DistrictName, &p.NearMetro, &p.Renovation, &p.AreaSqm,
			&p.Floor, &p.TotalFloors, &p.LandAreaSotka,
			&p.OwnerName, &p.OwnerPhone,
		)
		if err != nil {
			http.Error(w, "Ошибка чтения данных: "+err.Error(), http.StatusInternalServerError)
			return
		}
		properties = append(properties, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(properties)
}
