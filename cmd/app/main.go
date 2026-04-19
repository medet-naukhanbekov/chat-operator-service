package main

import (
	"log"
	"net/http"
	"time"

	httpDelivery "chat_operator_service/internal/delivery/http"
	storeRepo "chat_operator_service/internal/repository/store"
	"chat_operator_service/internal/usecase/chat"
)

func main() {
	repo := storeRepo.NewMemoryRepository()

	usecase := chat.NewUseCase(repo)

	handler := httpDelivery.NewHandler(usecase)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/chat/message", methodPOST(handler.HandleMessage))

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,

		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	log.Println("HTTP server started on :8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func methodPOST(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		next(w, r)
	}
}
