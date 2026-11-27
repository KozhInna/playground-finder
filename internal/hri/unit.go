// Package hri talks to the Helsinki Service Map API (HRI)
package hri

// Unit is one service point from the HRI API
type Unit struct {
	ID     int    `json:"id"`
	NameFI string `json:"name_fi"`
	NameEN string `json:"name_en"`
	Street string `json:"street_address_fi"`
	City   string `json:"address_city_fi"`
	// Pointers, so a missing coordinate (nil) differs from 0
	Latitude   *float64 `json:"latitude"`
	Longitude  *float64 `json:"longitude"`
	WWW        string   `json:"www_fi"`
	Phone      string   `json:"phone"`
	PictureURL string   `json:"picture_url"`
	DescFI     string   `json:"desc_fi"`
	DescEN     string   `json:"desc_en"`
}
