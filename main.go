package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

const (
    studentName  = "Angel Emanuel Rodriguez Corado"
    favorite     = "CVRBON VRMOR - Farruko"
    favoriteType = "album"
    apiVersion   = "1.0.1"
)

type FavoriteResponse struct {
	Name     string `json:"nombre"`
	Favorite string `json:"favorito"`
	Type     string `json:"tipo"`
	Version  string `json:"version"`
}

func favoriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	response := FavoriteResponse{
		Name:     studentName,
		Favorite: favorite,
		Type:     favoriteType,
		Version:  apiVersion,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("No se pudo generar la respuesta JSON: %v", err)
	}
}

func main() {
	http.HandleFunc("/api/favorito", favoriteHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	address := ":" + port
	log.Printf("API disponible en http://localhost:%s/api/favorito", port)
	log.Fatal(http.ListenAndServe(address, nil))
}
