package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type Location struct {
	ID        int      `json:"id"`
	Countries []string `json:"locations"`
}
type LocationWrapper struct {
	Index []Location `json:"index"`
}
type Date struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}
type DateWrapper struct {
	Index []Date `json:"index"`
}
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}
type RelationWrapper struct {
	Index []Relation `json:"index"`
}

var Artists []Artist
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
	err = json.NewDecoder(resp.Body).Decode(&Artists)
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
	err = json.NewDecoder(resp.Body).Decode(&relation)
	if err != nil {
		return err
	}
	return nil
}

func fetchAll() error {
	err := fetchArtist()
	if err != nil {
		return err
	}
	err = fetchLocation()
	if err != nil {
		return err
	}
	err = fetchDate()
	if err != nil {
		return err
	}
	err = fetchRelation()
	if err != nil {
		return err
	}
	return nil
}

// func main() {
// 	if err := fetchAll(); err != nil {
// 		log.Fatal(err)
// 	}

// 	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
// 		if r.URL.Path != "/" {
// 			http.Error(w, "Not Found", http.StatusNotFound)
// 			return
// 		}
// 		fmt.Fprintln(w, "Welcome to Groupie Tracker!")
// 	})
// 	log.Fatal(http.ListenAndServe(":8080", nil))
// }
