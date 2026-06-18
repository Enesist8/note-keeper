package main

import (
	"awesomeProject3/internal/api"
	"awesomeProject3/internal/storage"
	"flag"
	"fmt"
	_ "github.com/lib/pq"
	"log"
	"net/http"
)

func main() {
	storageType := flag.String("storageType", "memory", "postgres")
	flag.Parse()

	var store storage.Storage
	var err error

	switch *storageType {
	case "memory":
		store = storage.NewMemoryStorage()
		fmt.Println("using memory")

	case "postgres":
		connStr := "postgres://postgres:123@localhost:5432/postgres?sslmode=disable"
		store, err = storage.NewPostgresStorage(connStr)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("using postgres")
	default:
		log.Fatal("Unknown storage type")

	}

	handler := api.NewHandler(store)

	router := handler.SetupRoutes()

	http.ListenAndServe(":8080", router)

}
