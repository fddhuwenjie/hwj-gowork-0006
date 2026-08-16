package main

import (
	"log"
	"net/http"

	"seedlab/internal/clock"
	"seedlab/internal/httpapi"
	"seedlab/internal/service"
	"seedlab/internal/storage/memory"
)

func main() {
	store := memory.NewStore()
	svc := service.NewService(store, clock.RealClock{})
	handler := httpapi.NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/", handler.ServeHTTP)

	log.Println("种子萌发试验记录服务启动，监听 :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
