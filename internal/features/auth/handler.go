package auth

import (
	"encoding/json"
	"finance-tracker/internal/utils"
	"net/http"
)

// Handler - обработчики для аутентификации
type Handler struct {
	repo *Repository
}

// NewHandler - создаёт handler
func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// Register - регистрация нового пользователя
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	// Читаем JSON из запроса
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Валидация
	if req.Email == "" || req.Password == "" || req.Name == "" {
		http.Error(w, "Email, password and name are required", http.StatusBadRequest)
		return
	}

	// Проверяем что пользователь с таким email не существует
	existingUser, _ := h.repo.GetByEmail(r.Context(), req.Email)
	if existingUser != nil {
		http.Error(w, "User with this email already exists", http.StatusConflict)
		return
	}

	// Хешируем пароль
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Создаём пользователя
	user := &User{
		Email:    req.Email,
		Password: hashedPassword,
		Name:     req.Name,
	}

	userID, err := h.repo.Create(r.Context(), user)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	user.ID = userID

	// Генерируем JWT токен
	accessToken, err := utils.GenerateAccessToken(int(userID))
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Возвращаем токен и данные пользователя
	response := AuthResponse{
		AccessToken: accessToken,
		User:        *user,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// Login - вход пользователя
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	// Читаем JSON из запроса
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Валидация
	if req.Email == "" || req.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// Ищем пользователя по email
	user, err := h.repo.GetByEmail(r.Context(), req.Email)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// Проверяем пароль
	err = utils.VerifyPassword(user.Password, req.Password)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// Генерируем JWT токен
	accessToken, err := utils.GenerateAccessToken(int(user.ID))
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Возвращаем токен и данные пользователя
	response := AuthResponse{
		AccessToken: accessToken,
		User:        *user,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
