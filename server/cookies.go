package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type FavManufacturer struct {
	Type  string
	Value string
	Count string
}

type FavCategory struct {
	Type  string
	Value string
	Count string
}

type FavModel struct {
	Type string
	Value string
	Count int
}

func updateCookies(w http.ResponseWriter, r *http.Request, key string) {

	cookie, err := r.Cookie(key)
	var count int

	if err == nil {
		count, _ = strconv.Atoi(cookie.Value)
	} else {
		fmt.Println("No existing cookie for:\n", key)
	}

	count++

	http.SetCookie(w, &http.Cookie{
		Name:   key,
		Value:  strconv.Itoa(count),
		Path:   "/",
		MaxAge: 100,
		
	
	})

	fmt.Println("Updatet", key, "count:\n", count)

}

func getFavManufacturer(r *http.Request) FavManufacturer {

	var favManufacturer FavManufacturer
	maxCount := 0

	for _, cookie := range r.Cookies() {
		if strings.HasPrefix(cookie.Name, "manufacturer_") {
			count, _ := strconv.Atoi(cookie.Value)
			if count > maxCount {
				maxCount = count
				parts := strings.SplitN(cookie.Name, "_", 2)
				
				countString := fmt.Sprintf(", clicked %d times", count)

				favManufacturer = FavManufacturer{
					Type:  "Favourite manufacturer:",
					Value: parts[1],
					Count: countString,
				}

			}

		}

	}

	return favManufacturer
}

func getFavCategory(r *http.Request) FavCategory {

	var favCategory FavCategory
	maxCount := 4

	for _, cookie := range r.Cookies() {
		if strings.HasPrefix(cookie.Name, "category_") {
			count, _ := strconv.Atoi(cookie.Value)
			if count > maxCount {
				maxCount = count
				parts := strings.SplitN(cookie.Name, "_", 2)
				countString := fmt.Sprintf(", clicked %d times", count)

				favCategory = FavCategory{
					Type:  "Favourite category:",
					Value: parts[1],
					Count: countString,
				}

			}

		}

	}

	return favCategory
}




