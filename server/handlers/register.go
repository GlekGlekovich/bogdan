package handlers

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/timbutler/zxcvbn"
)

type UserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func passwordValidation(ctx context.Context, userData UserForm) error {
	password := userData.Password

	// At least 8 symbols
	if utf8.RuneCountInString(password) < 8 {
		return errors.New("Пароль должен быть от 8 символов")
	}

	// No more than 72 bytes because bcrypt algorithm cuts first 72 bytes from the specified ones
	if len(password) > 72 {
		return errors.New("Куда блять так разогнался, сократил быстро")
	}

	// check for match with user name, email or project name

	lowPass := strings.ToLower(password)
	lowName := strings.ToLower(strings.TrimSpace(userData.Name))
	lowEmail := strings.ToLower(strings.TrimSpace(userData.Email))

	containsName := utf8.RuneCountInString(lowName) >= 4 && strings.Contains(lowPass, lowName)
	containsEmail := utf8.RuneCountInString(lowEmail) >= 4 && strings.Contains(lowPass, lowEmail)

	if containsEmail || containsName {
		return errors.New("Слишком простой пароль")
	}

	// check for password strenght

	strength := zxcvbn.PasswordStrength(password, []string{
		userData.Email,
		userData.Name,
		"project name",
	})

	if strength.Score < 3 {
		return errors.New("Слишком простой пароль")
	}

	// Check for availability in databases with leaked passwords

	hash := fmt.Sprintf("%X", sha1.Sum([]byte(password)))
	prefix, suffix := hash[:5], hash[5:]

	passwordCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	_, _ = suffix, cancel

	req, err := http.NewRequestWithContext(passwordCtx, http.MethodGet, "https://api.pwnedpasswords.com/range/"+prefix, nil)
	if err != nil {
		return err
	}

	// Asks the server for which we send
	// request to add fake data for align size of packets for protect
	// traffic from interception by size
	req.Header.Set("Add-Padding", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	// Body - это открытый поток, по которому мы принимаем тело ответа, его данные,
	// поэтому его нужно руками закрывать после окончания работы с ответом
	// defer запустит метод Close после выполнения всей функции
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	for _, val := range body {
		fmt.Printf(string(val), "\n")
	}

	return nil
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Нельзя не Post", http.StatusUnauthorized)
	}

	var userData UserForm

	if err := json.NewDecoder(r.Body).Decode(&userData); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
	}

	// Validation

	if err := passwordValidation(r.Context(), userData); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
	}

	// Hashing

	// Send the response
}
