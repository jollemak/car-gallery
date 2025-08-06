package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Model struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	ManufacturerID int            `json:"manufacturerId"`
	CategoryID     int            `json:"categoryId"`
	Year           int            `json:"year"`
	Specifications Specifications `json:"specifications"`
	Image          string         `json:"image"`
	Manufacturer   Manufacturer
	Category       Category
}

type Specifications struct {
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

type PaginationData struct {
	Models          []Model
	Manufacturers   []Manufacturer
	Categories      []Category
	FavManufacturer FavManufacturer
	FavCategory     FavCategory
}

func handleCarPage(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	modelID := r.URL.Query().Get("id")
	if modelID == "" {
		http.Error(w, "Couldnt get modelID", http.StatusInternalServerError)
		return
	}

	modelChan := make(chan *Model)
	manufacturerChan := make(chan *Manufacturer)
	categoryChan := make(chan *Category)
	errChan := make(chan error, 3)

	go func() {
		model, err := fetchModel(modelID)
		if err != nil {
			errChan <- fmt.Errorf("unable to fetch model data: %v", err)
			modelChan <- nil
			return
		}
		modelChan <- model

	}()

	model := <-modelChan

	if model == nil {
		err := <-errChan
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	go func() {
		manufacturer, err := fetchManufacturer(model.ManufacturerID)
		if err != nil {
			errChan <- err
			http.Error(w, fmt.Sprintf("Unable to fetch manufacturer data: %v", err), http.StatusInternalServerError)
			return
		}

		manufacturerChan <- manufacturer
	}()

	go func() {
		category, err := fetchCategory(model.CategoryID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Unable to fetch category data: %v", err), http.StatusInternalServerError)
		}

		categoryChan <- category
	}()

	var manufacturer *Manufacturer
	var category *Category

	select {
	case manufacturer = <-manufacturerChan:
	case err := <-errChan:
		http.Error(w, fmt.Sprintf("Error fetching manufacturer: %v", err), http.StatusInternalServerError)
		return
	}

	select {
	case category = <-categoryChan:
	case err := <-errChan:
		http.Error(w, fmt.Sprintf("Error fetching category: %v", err), http.StatusInternalServerError)
		return
	}

	updateCookies(w, r, "manufacturer_"+manufacturer.Name)
	updateCookies(w, r, "category_"+category.Name)

	type TemplateData struct {
		Model        Model
		Manufacturer Manufacturer
		Category     Category
	}

	data := TemplateData{
		Model:        *model,
		Manufacturer: *manufacturer,
		Category:     *category,
	}

	// Parse the template with custom functions

	tmpl, err := template.ParseFiles("static/car.html")
	if err != nil {
		http.Error(w, "coult not create template", http.StatusInternalServerError)
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	tmpl.Execute(w, data)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Fetch all models, manufacturers, and categories from api using goroutines

	modelsChan := make(chan []Model)
	manChan := make(chan []Manufacturer)
	catChan := make(chan []Category)
	errChan := make(chan error, 3)

	go func() {

		models, err := fetchAllModels("http://localhost:3000/api/models")
		if err != nil {
			errChan <- fmt.Errorf("unabla to fetch models: %v", err)
			return
		}

		modelsChan <- models
	}()

	models := <-modelsChan

	go func() {
		manufacturers, err := fetchAllManufacturers("http://localhost:3000/api/manufacturers")
		if err != nil {
			errChan <- fmt.Errorf("unable to fetch manufacturers: %v", err)
			return
		}

		manChan <- manufacturers
	}()

	go func() {
		categories, err := fetchAllCategories("http://localhost:3000/api/categories")
		if err != nil {
			errChan <- fmt.Errorf("unable to fetch categories: %v", err)
			return
		}

		catChan <- categories
	}()

	var categories []Category
	var manufacturers []Manufacturer

	select {
	case manufacturers = <-manChan:
	case err := <-errChan:
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	select {
	case categories = <-catChan:
	case err := <-errChan:
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//Get all the queries from index.html
	query := r.URL.Query().Get("query")
	manufacturerID := r.URL.Query().Get("manufacturer")
	categoryID := r.URL.Query().Get("category")
	year := r.URL.Query().Get("year")

	//Fetch manufacturer and category and update cookies:
	//Convert id strings to integers
	catID, _ := strconv.Atoi(categoryID)
	manID, _ := strconv.Atoi(manufacturerID)

	//Fetch specific manufacturer/category based on users choises
	category, _ := fetchCategory(catID)
	manufacturer, _ := fetchManufacturer(manID)

	//Update cookies
	if manufacturerID != "" {
		updateCookies(w, r, "manufacturer_"+manufacturer.Name)
	}
	if categoryID != "" {
		updateCookies(w, r, "category_"+category.Name)
	}

	var filtered []Model

	filteredModels := filterModels(models, manufacturerID, categoryID, year)

	if query != "" {
		for _, model := range models {
			if strings.Contains(strings.ToLower(model.Name), strings.ToLower(query)) {
				filtered = append(filtered, model)
				manufacturer, _ := fetchManufacturer(model.ManufacturerID)
				updateCookies(w, r, "manufacturer_"+manufacturer.Name)
			}
		}
	} else {
		filtered = filteredModels
	}

	models = filtered

	FavManufacturer := getFavManufacturer(r)
	FavCategory := getFavCategory(r)

	data := PaginationData{
		Models:          models,
		Manufacturers:   manufacturers,
		Categories:      categories,
		FavManufacturer: FavManufacturer,
		FavCategory:     FavCategory,
	}

	// Render the template

	tmpl, err := template.ParseFiles("static/index.html")
	if err != nil {
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		fmt.Println(err)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, data)

}

func handleCompare(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	models, err := fetchAllModels("http://localhost:3000/api/models")
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to fetch models: %v", err), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("static/compare.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Unablet to parse html file: %v", err), http.StatusInternalServerError)
		return
	}

	r.ParseForm()

	options := r.Form["options"]

	var comparedCars []Model

	for i, model := range models {
		for _, option := range options {
			if option == model.Name {
				models = append(models, model)

				manufacturer, _ := fetchManufacturer(model.ManufacturerID)
				models[i].Manufacturer = *manufacturer

				category, _ := fetchCategory(model.CategoryID)
				models[i].Category = *category

				comparedCars = append(comparedCars, models[i])
			}

		}

	}

	if len(comparedCars) >= 1 {
		data := PaginationData{
			Models: comparedCars,
		}
		w.WriteHeader(http.StatusOK)
		tmpl.Execute(w, data)

	} else {
		w.WriteHeader(http.StatusOK)
		tmpl.Execute(w, nil)
	}

}

func main() {

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/car", handleCarPage)
	http.HandleFunc("/compare", handleCompare)
	fmt.Println("Server running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))

}

// filterModels suodattaa autot käyttäjän valintojen perusteella
func filterModels(models []Model, manufacturerID, categoryID, year string) []Model {

	var filtered []Model

	manID, _ := strconv.Atoi(manufacturerID)
	catID, _ := strconv.Atoi(categoryID)
	yearID, _ := strconv.Atoi(year)

	for _, model := range models {
		if (manID == 0 || model.ManufacturerID == manID) &&
			(catID == 0 || model.CategoryID == catID) &&
			(yearID == 0 || model.Year == yearID) {
			filtered = append(filtered, model)
		}
	}
	return filtered
}
