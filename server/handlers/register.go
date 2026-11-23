package handlers

import (
	"encoding/json"
	"net/http"
)

type UserForm struct {
	User     string `json:"user"`
	Password string `json:"password"`
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Нельзя не Post", http.StatusUnauthorized)
	}

	var req UserForm

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
	}

	// Валидация

	// Хэширование

	// Отправка данных клиенту
}
