package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	apperrors "github.com/naruneph/go-micro/pkg/errors"
	"github.com/naruneph/go-micro/pkg/httputil"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/pkg/validator"
	"github.com/naruneph/go-micro/services/auth/internal/domain"
	"github.com/naruneph/go-micro/services/auth/internal/service"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	userService service.UserService
	validator   *validator.Validator
	logger      *logger.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService service.UserService, log *logger.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator.New(),
		logger:      log,
	}
}

// Authenticate handles user authentication
func (h *UserHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	var input domain.AuthenticateInput
	if err := httputil.DecodeJSON(r, &input); err != nil {
		httputil.Error(w, err)
		return
	}

	if err := h.validator.Validate(input); err != nil {
		httputil.Error(w, apperrors.InvalidInput(err.Error()))
		return
	}

	result, err := h.userService.Authenticate(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httputil.Success(w, http.StatusOK, result.Message, result.User)
}

// Create handles user creation
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateUserInput
	if err := httputil.DecodeJSON(r, &input); err != nil {
		httputil.Error(w, err)
		return
	}

	if err := h.validator.Validate(input); err != nil {
		httputil.Error(w, apperrors.InvalidInput(err.Error()))
		return
	}

	user, err := h.userService.Create(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httputil.Created(w, user)
}

// GetByID handles getting a user by ID
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		httputil.Error(w, apperrors.BadRequest("invalid user ID"))
		return
	}

	user, err := h.userService.GetByID(r.Context(), id)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httputil.OK(w, user)
}

// GetAll handles getting all users
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetAll(r.Context())
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httputil.OK(w, users)
}

// Update handles user updates
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		httputil.Error(w, apperrors.BadRequest("invalid user ID"))
		return
	}

	var input domain.UpdateUserInput
	if err := httputil.DecodeJSON(r, &input); err != nil {
		httputil.Error(w, err)
		return
	}

	if err := h.validator.Validate(input); err != nil {
		httputil.Error(w, apperrors.InvalidInput(err.Error()))
		return
	}

	user, err := h.userService.Update(r.Context(), id, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httputil.OK(w, user)
}

// Delete handles user deletion
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		httputil.Error(w, apperrors.BadRequest("invalid user ID"))
		return
	}

	if err := h.userService.Delete(r.Context(), id); err != nil {
		h.handleServiceError(w, err)
		return
	}

	httputil.NoContent(w)
}

func (h *UserHandler) parseID(r *http.Request) (int64, error) {
	idStr := chi.URLParam(r, "id")
	return strconv.ParseInt(idStr, 10, 64)
}

func (h *UserHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		httputil.Error(w, apperrors.AuthenticationFailed("invalid email or password"))
	case errors.Is(err, service.ErrUserNotFound):
		httputil.Error(w, apperrors.NotFound("user"))
	case errors.Is(err, service.ErrUserInactive):
		httputil.Error(w, apperrors.Forbidden("user account is inactive"))
	case errors.Is(err, service.ErrEmailExists):
		httputil.Error(w, apperrors.Conflict("user with this email"))
	default:
		h.logger.Error("internal error", "error", err)
		httputil.Error(w, apperrors.Internal(err, ""))
	}
}
