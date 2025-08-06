package main

 import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func fetchAllCategories(apiURL string) ([]Category, error) {

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("unable to get api response: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response body: %v", err)
	}

	categories := []Category{}

	err = json.Unmarshal(body, &categories)
	if err != nil {
		return nil, fmt.Errorf("unable to unmarshal json data:%v", err)
	}

	return categories, nil

}

func fetchAllManufacturers(apiURL string) ([]Manufacturer, error) {

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("unable to get api response: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response body: %v", err)
	}

	manufacturers := []Manufacturer{}

	err = json.Unmarshal(body, &manufacturers)
	if err != nil {
		return nil, fmt.Errorf("unable to unmarshal json data:%v", err)
	}

	return manufacturers, nil

}

func fetchAllModels(apiURL string) ([]Model, error) {

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("unable to get api response: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response body: %v", err)
	}

	models := []Model{}

	err = json.Unmarshal(body, &models)
	if err != nil {
		return nil, fmt.Errorf("unable to unmarshal json data:%v", err)
	}

	return models, nil

}
 
