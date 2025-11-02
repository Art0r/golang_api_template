package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Art0r/golang_api_template/internal"
	home "github.com/Art0r/golang_api_template/internal/api/home"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Print("Error loading .env file")
	}

	r := mux.NewRouter()

	home.SetHomeRoutes(r)

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir(internal.AppConfig.StaticDir))))

	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	hostAndPort := fmt.Sprintf("%s:%s", host, port)

	server := &http.Server{
		Handler:           r,
		Addr:              hostAndPort,
		WriteTimeout:      15 * time.Second,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 15 * time.Second,
	}

	fmt.Printf("Server running on http://%s\n", hostAndPort)
	log.Fatal(server.ListenAndServe())
}
