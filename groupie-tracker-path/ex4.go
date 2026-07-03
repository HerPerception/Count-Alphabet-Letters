package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Location struct {
	ID        int      `json:"id"`
	Countries []string `json:"locations"`
}
type LocationWrapper struct {
	Index []Location `json:"index"`
}
type Date struct {
	ID    int    `json:"id"`
	Dates string `json:"dates"`
}
type DateWrapper struct {
	Index []Date `json:"index"`
}
type Relation struct {
	ID            int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}
type RelationWrapper struct {
	Index []Relation `json:"index"`
}

var artists []Artist
var location LocationWrapper
var dates DateWrapper
var relation RelationWrapper
var artisturl = "https://groupietrackers.herokuapp.com/api/artists"
var locationurl = "https://groupietrackers.herokuapp.com/api/locations"
var datesurl = "https://groupietrackers.herokuapp.com/api/dates"
var relationurl = "https://groupietrackers.herokuapp.com/api/relation"
var client = &http.Client{Timeout: 5 * time.Second}

func fetchArtist() error {
	resp, err := client.Get(artisturl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%d: %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	err = json.NewDecoder(resp.Body).Decode(&artists)
	if err != nil {
		return err
	}
	return nil
}

func fetchLocation() error {
	resp, err := client.Get(locationurl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%d: %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	err = json.NewDecoder(resp.Body).Decode(&location)
	if err != nil {
		return err
	}
	return nil
}

func fetchDate() error {
	resp, err := client.Get(datesurl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%d: %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	err = json.NewDecoder(resp.Body).Decode(&dates)
	if err != nil {
		return err
	}
	return nil
}
func fetchRelation() error {
	resp, err := client.Get(relationurl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%d: %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	err = json.NewDecoder(resp.Body).Decode(&dates)
	if err != nil {
		return err
	}
	return nil
}
