package main

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
	"net/http"
	"encoding/json"

	
)

type URL struct {
	Id          string `json:"id"`
	OriginalUrl string `json:"original_url"`
	ShortUrl    string `json:"short_url"`
	CreatedAt   string `json:"created_at"`
}

/*
in memory DB ;
123456--->{
"id":"123456","original_url":"https://www.google.com",
"short_url":"http://localhost:8080/123456",
"created_at":"2024-06-01T12:00:00Z"
}
*/
var urlDB = make(map[string]URL)

func generateShortUrl(originalUrl string) string {
	hasher := md5.New()               //a checksum to convert the original url into a unique hash
	hasher.Write([]byte(originalUrl)) //it helps to convert the original string into a byte slice
	data := hasher.Sum(nil)           //it returns the checksum of the original url in byte slice
	hash := hex.EncodeToString(data)  //it converts the byte slice into a hexadecimal string
	shortUrl := hash[:6]              //it takes the first 6 characters of the hash as the short url
	return shortUrl
}

func createShortUrl(originalUrl string) string {
	shortUrl := generateShortUrl(originalUrl)
	id := shortUrl
	urlDB[id] = URL{
		Id:          id,
		OriginalUrl: originalUrl,
		ShortUrl:    shortUrl,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	return shortUrl
}

func getUrl(id string) (URL, error) {
	url, exists := urlDB[id]
	if !exists {
		return URL{}, errors.New("URL not found")
	}
	return url, nil
}

func rootpagehandler(w http.ResponseWriter, r *http.Request) {
 fmt.Fprintf(w, "Received request: %s %s", r.Method, r.URL.Path)
}

func shortURLhandler(w http.ResponseWriter, r *http.Request) {
      var data struct{
		URL string `json:"url"`
	  }
	  err:=json.NewDecoder(r.Body).Decode(&data)
	  if err!=nil {
		http.Error(w,"Invalid request body", http.StatusBadRequest)
		return
	  }

	  shortUrl_:=createShortUrl(data.URL)

	  response := struct {
			ShortURL string `json:"short_url"`
		}{ShortURL: shortUrl_}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	id:= r.URL.Path[len("/redirect/"):] // Extract the ID from the URL path
	url, err := getUrl(id)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url.OriginalUrl, http.StatusMovedPermanently)
}
func main() {
	fmt.Println("Starting URL shortener!")


	//Registering the HTTP handlers
	http.HandleFunc("/", rootpagehandler)
	http.HandleFunc("/shortner", shortURLhandler)
	http.HandleFunc("/redirect/", redirectHandler)

	//Starting the Http Server
	fmt.Println("Starting the HTTP server on port 8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting the HTTP server:", err)
	}
}
