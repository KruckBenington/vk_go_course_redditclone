package user

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"redditclone/internal/common"
	"redditclone/internal/domain"
)

type UserHandler struct {
	service *UserService
}

func NewUserHandler(service *UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.GetAll()
	if err != nil {
		common.WriteJSONError(w, http.StatusInternalServerError, domain.NewJsonError("internal server error"), err)
		return
	}

	common.WriteJSON(w, http.StatusOK, posts)
}

func (h *UserHandler) GetUserByIdHandler(w http.ResponseWriter, r *http.Request) {
	idValue := r.PathValue("postId")

	if len(idValue) == 0 {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("invalid user id"), nil)
		return
	}

	currPost, err := h.service.Get(idValue)
	if err != nil {
		common.WriteJSONError(w, http.StatusNotFound, domain.NewJsonError("user not found"), err)
		return
	}

	common.WriteJSON(w, http.StatusOK, currPost)
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("bad request"), err)
		return
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	defer r.Body.Close()

	var credentials domain.Credentials
	err = dec.Decode(&credentials)
	if err != nil {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("bad request"), err)
		return
	}

	token, err := h.service.Register(credentials)

	switch {
	case errors.Is(err, ErrUserAlreadyExists):
		common.WriteJSONError(w, http.StatusUnprocessableEntity,
			domain.NewValidationError("body", "username", "already exists"), err)
		return
	case errors.Is(err, ErrUsernameWrongLength):
		common.WriteJSONError(w, http.StatusUnprocessableEntity,
			domain.NewValidationError("body", "username", "wrong length"), err)
		return
	case errors.Is(err, ErrUsernameWrongPattern):
		common.WriteJSONError(w, http.StatusUnprocessableEntity,
			domain.NewValidationError("body", "username", "wrong pattern"), err)
		return
	case errors.Is(err, ErrWrongPasswordLength):
		common.WriteJSONError(w, http.StatusUnprocessableEntity,
			domain.NewValidationError("body", "username", "wrong password length"), err)
		return
	}

	if err != nil {
		common.WriteJSONError(w, http.StatusUnprocessableEntity, domain.NewJsonError("bad request"), err)
		return
	}

	common.WriteJSON(w, http.StatusCreated, domain.AuthentificationResponse{Token: token})
}

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("bad request"), err)
		return
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	defer r.Body.Close()

	var credentials domain.Credentials
	err = dec.Decode(&credentials)
	if err != nil {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("bad request"), err)
		return
	}

	token, err := h.service.Login(credentials)
	if errors.Is(err, ErrUserNotFound) {
		common.WriteJSONError(w, http.StatusUnauthorized, domain.NewJsonError("user not found"), err)
		return
	}
	if errors.Is(err, ErrWrongPassword) {
		common.WriteJSONError(w, http.StatusUnauthorized, domain.NewJsonError("invalid password"), err)
		return
	}
	if err != nil {
		common.WriteJSONError(w, http.StatusUnprocessableEntity,
			domain.NewValidationError("body", "username", "already exists"), err)
		return
	}

	common.WriteJSON(w, http.StatusOK, domain.AuthentificationResponse{Token: token})
}
