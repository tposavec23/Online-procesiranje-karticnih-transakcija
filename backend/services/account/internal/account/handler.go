package account

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"sevenpay/backend/libs/auth"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type createUserRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Role      Role   `json:"role"`
}

type updateRoleRequest struct {
	Role Role `json:"role"`
}

type updateUserRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Username  string `json:"username"`
	Password  string `json:"password"`
}
type Handler struct {
	auth   *AuthService
	tokens *auth.Tokens
	users  *UserService
}

func NewHandler(authService *AuthService, tokens *auth.Tokens, users *UserService) *Handler {
	return &Handler{auth: authService, tokens: tokens, users: users}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", h.login)
	admin := h.tokens.RequireRole(auth.RoleAdmin)
	mux.Handle("GET /api/users", admin(http.HandlerFunc(h.listUsers)))
	mux.Handle("POST /api/users", admin(http.HandlerFunc(h.createUser)))
	mux.Handle("PATCH /api/users/{id}/role", admin(http.HandlerFunc(h.updateRole)))
	mux.Handle("PATCH /api/users/{id}", admin(http.HandlerFunc(h.updateUser)))
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	user, err := h.auth.login(r.Context(), req.Username, req.Password)
	if errors.Is(err, errInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err != nil {
		log.Printf("login: %v", err)
		writeError(w, http.StatusInternalServerError, "login failed")
		return
	}

	token, err := h.tokens.Issue(auth.User{ID: user.ID, Role: auth.Role(user.Role)})
	if err != nil {
		log.Printf("issue token: %v", err)
		writeError(w, http.StatusInternalServerError, "login failed")
		return
	}

	writeJSON(w, http.StatusOK, loginResponse{Token: token, User: user})
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.listUsers(r.Context())
	if err != nil {
		log.Printf("list users: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to load users")
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if verr := req.validate(); verr != nil {
		writeFieldError(w, http.StatusBadRequest, verr)
		return
	}

	user, err := h.users.createUser(r.Context(), CreateUserInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Username:  req.Username,
		Password:  req.Password,
		Role:      req.Role,
	})

	if errors.Is(err, errUsernameTaken) {
		writeFieldError(w, http.StatusConflict,
			&validationError{Field: "username", Code: "username_taken"})
		return
	}
	if err != nil {
		log.Printf("create user: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *Handler) updateRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req updateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if verr := req.validate(); verr != nil {
		writeFieldError(w, http.StatusBadRequest, verr)
		return
	}

	actor, _ := auth.UserFromContext(r.Context())
	user, err := h.users.updateRole(r.Context(), actor.ID, id, req.Role)
	if errors.Is(err, errOwnRoleChange) {
		writeError(w, http.StatusConflict, "cannot change own role")
		return
	}
	if errors.Is(err, errForbidden) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if errors.Is(err, errUserNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		log.Printf("update user role: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to update user role")
		return
	}

	writeJSON(w, http.StatusOK, user)

	// Saving the changes is added in WBL-143.
	writeError(w, http.StatusNotImplemented, "not implemented")
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if verr := req.validate(); verr != nil {
		writeFieldError(w, http.StatusBadRequest, verr)
		return
	}

	user, err := h.users.updateUser(r.Context(), UpdateUserInput{
		ID:        id,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Username:  req.Username,
		Password:  req.Password,
	})
	if errors.Is(err, errUsernameTaken) {
		writeFieldError(w, http.StatusConflict,
			&validationError{Field: "username", Code: "username_taken"})
		return
	}
	if errors.Is(err, errUserNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		log.Printf("update user: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to update user")
		return
	}

	writeJSON(w, http.StatusOK, user)
}
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeFieldError(w http.ResponseWriter, status int, e *validationError) {
	writeJSON(w, status, e)
}
