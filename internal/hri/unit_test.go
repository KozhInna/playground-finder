package hri

import (
	"encoding/json"
	"os"
	"testing"
)

// loadSample decodes the saved HRI response into units
func loadSample(t *testing.T) []Unit {
	t.Helper()

	data, err := os.ReadFile("testdata/units.json")
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}

	var units []Unit
	if err := json.Unmarshal(data, &units); err != nil {
		t.Fatalf("decode sample: %v", err)
	}
	return units
}

// byID finds one unit in the decoded sample
func byID(t *testing.T, units []Unit, id int) Unit {
	t.Helper()

	for _, u := range units {
		if u.ID == id {
			return u
		}
	}
	t.Fatalf("unit %d not found in sample", id)
	return Unit{}
}

func TestDecodeSample_Count(t *testing.T) {
	units := loadSample(t)

	if len(units) != 2 {
		t.Fatalf("got %d units, want 2", len(units))
	}
}

func TestDecodeSample_FullUnit(t *testing.T) {
	u := byID(t, loadSample(t), 13)

	if u.NameFI != "Leikkipuisto Kannelmäki" {
		t.Errorf("NameFI = %q", u.NameFI)
	}
	if u.NameEN != "Playground Kannelmäki" {
		t.Errorf("NameEN = %q", u.NameEN)
	}
	if u.Street != "Kanneltie 1a" {
		t.Errorf("Street = %q", u.Street)
	}
	if u.City != "Helsinki" {
		t.Errorf("City = %q", u.City)
	}
	if u.Phone != "+358 9 310 41613" {
		t.Errorf("Phone = %q", u.Phone)
	}
	if u.WWW == "" || u.PictureURL == "" || u.DescFI == "" || u.DescEN == "" {
		t.Errorf("expected www, picture and both descriptions to be set: %+v", u)
	}

	if u.Latitude == nil || u.Longitude == nil {
		t.Fatalf("coordinates should be set, got lat=%v lon=%v", u.Latitude, u.Longitude)
	}
	if *u.Latitude != 60.241436 {
		t.Errorf("Latitude = %v, want 60.241436", *u.Latitude)
	}
	if *u.Longitude != 24.880224 {
		t.Errorf("Longitude = %v, want 24.880224", *u.Longitude)
	}
}

func TestDecodeSample_NoCoordinates(t *testing.T) {
	u := byID(t, loadSample(t), 68943)

	// null or absent in JSON must become a nil pointer, not 0
	if u.Latitude != nil {
		t.Errorf("Latitude = %v, want nil", *u.Latitude)
	}
	if u.Longitude != nil {
		t.Errorf("Longitude = %v, want nil", *u.Longitude)
	}
	if u.City != "Kauniainen" {
		t.Errorf("City = %q, want Kauniainen", u.City)
	}
}

func TestDecodeSample_MissingTextIsEmpty(t *testing.T) {
	u := byID(t, loadSample(t), 68943)

	// null or absent text fields decode to "", the Go zero value
	if u.NameEN != "" {
		t.Errorf("NameEN = %q, want empty", u.NameEN)
	}
	if u.Phone != "" {
		t.Errorf("Phone = %q, want empty", u.Phone)
	}
	if u.PictureURL != "" {
		t.Errorf("PictureURL = %q, want empty", u.PictureURL)
	}
	if u.DescEN != "" {
		t.Errorf("DescEN = %q, want empty", u.DescEN)
	}
	if u.NameFI == "" || u.DescFI == "" {
		t.Errorf("FI name and description should be set: %+v", u)
	}
}

func TestDecode_ZeroCoordinateIsNotNil(t *testing.T) {
	// A real 0 must stay different from "missing"
	var u Unit
	if err := json.Unmarshal([]byte(`{"id":1,"latitude":0,"longitude":0}`), &u); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if u.Latitude == nil || *u.Latitude != 0 {
		t.Errorf("Latitude = %v, want pointer to 0", u.Latitude)
	}
	if u.Longitude == nil || *u.Longitude != 0 {
		t.Errorf("Longitude = %v, want pointer to 0", u.Longitude)
	}
}
