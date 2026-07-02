package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func fetchAll() {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://groupietrackers.herokuapp.com/api/images/queen.jpeg")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	json.Unmarshal()
}
