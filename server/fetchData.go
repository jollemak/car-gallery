package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func fetchModel(modelID string) (*Model, error) {

	apiURL := fmt.Sprintf("http://localhost:3000/api/models/%s", modelID)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned non-200 code: %v", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read the API: %v", err)

	}

	model := Model{}

	err = json.Unmarshal(body, &model)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling json data:%v ", err)
	}

	return &model, nil

}

func fetchManufacturer(manufacturerID int) (*Manufacturer, error) {

	apiURL := fmt.Sprintf("http://localhost:3000/api/manufacturers/%d", manufacturerID)
	

	resp, err := http.Get(apiURL)
	if err != nil {
		log.Printf("HTTP request failed: %v\n", err)
		return nil, fmt.Errorf("unable to call API: %v", err)
	}

	defer resp.Body.Close()



	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned non 200-code: %v", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read json data: %v", err)
	}

	manufacturer := Manufacturer{}

	json.Unmarshal(body, &manufacturer)

	return &manufacturer, nil

}

func fetchCategory(categoryID int)(*Category,error){

	apiURL := fmt.Sprintf("http://localhost:3000/api/categories/%d", categoryID)

	resp, err := http.Get(apiURL) 
	if err !=nil{
		return nil, fmt.Errorf("could not get api url: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return nil, fmt.Errorf("could not read json data from API: %v", err)
	}

	category := Category{}

	json.Unmarshal(body, &category)

	return &category, nil


}

