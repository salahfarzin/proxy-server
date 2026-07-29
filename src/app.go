package src

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/salahfarzin/proxy-server/src/handlers"
)

func Start() {
	http.HandleFunc("/", handlers.Proxy)
	http.HandleFunc("/download/", handlers.Download)
	http.HandleFunc("/ping", handlers.Ping)
	http.HandleFunc("/syncDate", handlers.SyncDate)

	port := os.Getenv("APP_PORT")

	fmt.Printf("Listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))
}
