package post

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"redditclone/internal/common"
	"redditclone/internal/domain"
	"redditclone/internal/middleware"
)

type PostHandler struct {
	service *PostService
}

func NewPostHandler(service *PostService) *PostHandler {
	return &PostHandler{service: service}
}

func (h *PostHandler) GetAllPostsHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.GetAll()
	if err != nil {
		common.WriteJSONError(w, http.StatusInternalServerError, domain.NewJsonError("internal server error"), err)
		return
	}

	common.WriteJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) GetAllCategoryPostsHandler(w http.ResponseWriter, r *http.Request) {
	categoryValue := r.PathValue("category")
	if len(categoryValue) == 0 {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("invalid category"), nil)
		return
	}

	posts, err := h.service.GetAllByCategory(categoryValue)
	if err != nil {
		common.WriteJSONError(w, http.StatusNotFound, domain.NewJsonError("posts not found"), err)
		return
	}

	common.WriteJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) GetPostByIdHandler(w http.ResponseWriter, r *http.Request) {
	idValue := r.PathValue("postId")

	if len(idValue) == 0 {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("invalid post id"), nil)
		return
	}

	currPost, err := h.service.Get(idValue)
	if err != nil {
		common.WriteJSONError(w, http.StatusNotFound, domain.NewJsonError("post not found"), err)
		return
	}

	common.WriteJSON(w, http.StatusOK, currPost)
}

func (h *PostHandler) AddPost(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("bad request"), err)
		return
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	defer r.Body.Close()

	var createPostRequest domain.CreatePostRequest
	err = dec.Decode(&createPostRequest)
	if err != nil {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("bad request"), err)
		return
	}

	currentUser, err := middleware.GetUserFromContext(r.Context())
	if err != nil {
		common.WriteJSONError(w, http.StatusInternalServerError, domain.NewJsonError("internal server error"), err)
		return
	}

	post, err := h.service.AddPost(createPostRequest, *currentUser)
	if errors.Is(err, ErrWrongPostFields) {
		common.WriteJSONError(w, http.StatusBadRequest, domain.NewJsonError("bad request"), err)
		return
	}

	common.WriteJSON(w, http.StatusCreated, post)
}
