package candidate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/remotely-works/frontend-challenge/server/internal/httpx"
	"github.com/remotely-works/frontend-challenge/server/internal/storage"
)

type Handler struct {
	log            *slog.Logger
	repo           Repository
	store          storage.PictureStore
	maxUploadBytes int64
	mux            *http.ServeMux
}

func NewHandler(log *slog.Logger, repo Repository, store storage.PictureStore, maxUploadBytes int64) *Handler {
	h := &Handler{
		log:            log,
		repo:           repo,
		store:          store,
		maxUploadBytes: maxUploadBytes,
		mux:            http.NewServeMux(),
	}

	h.mux.HandleFunc("GET /candidates", h.List)
	h.mux.HandleFunc("POST /candidates", h.Create)
	h.mux.HandleFunc("PATCH /candidates/{id}", h.Update)
	h.mux.HandleFunc("GET /candidates/{id}", h.Get)
	h.mux.HandleFunc("DELETE /candidates/{id}", h.Delete)

	return h
}

type ListResponse struct {
	Total      int          `json:"total"`
	Candidates []*Candidate `json:"candidates"`
	Pagination pagination   `json:"pagination"`
}

type pagination struct {
	PerPage    int `json:"per_page"`
	Page       int `json:"page"`
	TotalPages int `json:"total_pages"`
}

const perPage = 25

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}

	candidates, total, err := h.repo.List(r.Context(), page, perPage)
	if err != nil {
		h.error(w, http.StatusInternalServerError, httpx.Err("internal server error"))
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	h.ok(w, http.StatusOK, ListResponse{
		Total:      total,
		Candidates: candidates,
		Pagination: pagination{
			PerPage:    perPage,
			Page:       page,
			TotalPages: totalPages,
		},
	})
}

type CreateRequest struct {
	FirstName string
	LastName  string
	Email     string
	Phone     string
	Skills    []string
}

var emailRegex = regexp.MustCompile(`^.+@.+\..+$`)

func (r CreateRequest) Validate() []httpx.FieldError {
	var errs []httpx.FieldError

	if strings.TrimSpace(r.FirstName) == "" {
		errs = append(errs, httpx.FieldErr("first_name", "First name is required"))
	}
	if strings.TrimSpace(r.LastName) == "" {
		errs = append(errs, httpx.FieldErr("last_name", "Last name is required"))
	}
	if strings.TrimSpace(r.Phone) == "" {
		errs = append(errs, httpx.FieldErr("phone", "Phone number is required"))
	}
	if !emailRegex.MatchString(r.Email) {
		errs = append(errs, httpx.FieldErr("email", "Enter a valid email address"))
	}
	for i, s := range r.Skills {
		if strings.TrimSpace(s) == "" {
			errs = append(errs, httpx.FieldErr(fmt.Sprintf("skills[%d]", i), "Skill cannot be empty"))
		}
	}

	return errs
}

func (r CreateRequest) ToCandidate(pictureURL string) *Candidate {
	return &Candidate{
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Email:     r.Email,
		Phone:     r.Phone,
		Picture:   pictureURL,
		Skills:    r.Skills,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, err := h.parseFormRequest(w, r)
	if err != nil {
		h.error(w, http.StatusBadRequest, httpx.Err("invalid form"))
		return
	}

	pic := h.uploadPicture(r.Context(), r)
	if pic.fieldErr != nil {
		h.error(w, http.StatusBadRequest, *pic.fieldErr)
		return
	}
	if pic.missing {
		h.error(w, http.StatusBadRequest, httpx.FieldErr("picture", "Please add a profile picture"))
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		_ = h.store.Delete(r.Context(), filenameFromURL(pic.url))
		h.errors(w, http.StatusBadRequest, errs)
		return
	}

	if _, err := h.repo.FindByEmail(r.Context(), req.Email); err == nil {
		_ = h.store.Delete(r.Context(), filenameFromURL(pic.url))
		h.error(w, http.StatusBadRequest, httpx.FieldErr("email", "This email is already registered"))
		return
	}

	created, err := h.repo.Create(r.Context(), req.ToCandidate(pic.url))
	if err != nil {
		_ = h.store.Delete(r.Context(), filenameFromURL(pic.url))
		h.error(w, http.StatusInternalServerError, httpx.Err("internal server error"))
		return
	}

	h.ok(w, http.StatusCreated, created)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		h.error(w, http.StatusNotFound, httpx.Err("not found"))
		return
	}

	req, err := h.parseFormRequest(w, r)
	if err != nil {
		h.error(w, http.StatusBadRequest, httpx.Err("invalid form"))
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		h.errors(w, http.StatusBadRequest, errs)
		return
	}

	found, err := h.repo.FindByEmail(r.Context(), req.Email)
	if err == nil && found.ID != id {
		h.error(w, http.StatusBadRequest, httpx.FieldErr("email", "This email is already registered"))
		return
	}

	pic := h.uploadPicture(r.Context(), r)
	if pic.fieldErr != nil {
		h.error(w, http.StatusBadRequest, *pic.fieldErr)
		return
	}

	pictureURL := existing.Picture
	if !pic.missing {
		pictureURL = pic.url
	}

	toUpdate := req.ToCandidate(pictureURL)
	toUpdate.ID = id

	updated, err := h.repo.Update(r.Context(), toUpdate)
	if err != nil {
		if !pic.missing {
			_ = h.store.Delete(r.Context(), filenameFromURL(pic.url))
		}
		if errors.Is(err, ErrNotFound) {
			h.error(w, http.StatusNotFound, httpx.Err("not found"))
			return
		}
		h.error(w, http.StatusInternalServerError, httpx.Err("internal server error"))
		return
	}

	if !pic.missing {
		_ = h.store.Delete(r.Context(), filenameFromURL(existing.Picture))
	}

	h.ok(w, http.StatusOK, updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		h.error(w, http.StatusNotFound, httpx.Err("not found"))
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			h.error(w, http.StatusNotFound, httpx.Err("not found"))
			return
		}
		h.error(w, http.StatusInternalServerError, httpx.Err("internal server error"))
		return
	}

	_ = h.store.Delete(r.Context(), filenameFromURL(existing.Picture))

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	candidate, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		h.error(w, http.StatusNotFound, httpx.Err("not found"))
		return
	}

	h.ok(w, http.StatusOK, candidate)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) parseFormRequest(w http.ResponseWriter, r *http.Request) (*CreateRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 50<<20)
	if err := r.ParseMultipartForm(h.maxUploadBytes); err != nil {
		return nil, err
	}
	skills := r.Form["skills"]
	if skills == nil {
		skills = []string{}
	}
	return &CreateRequest{
		FirstName: r.FormValue("first_name"),
		LastName:  r.FormValue("last_name"),
		Email:     r.FormValue("email"),
		Phone:     r.FormValue("phone"),
		Skills:    skills,
	}, nil
}

type pictureSaveResult struct {
	url      string
	missing  bool
	fieldErr *httpx.FieldError
}

func (h *Handler) uploadPicture(ctx context.Context, r *http.Request) pictureSaveResult {
	file, _, err := r.FormFile("picture")
	if errors.Is(err, http.ErrMissingFile) {
		return pictureSaveResult{missing: true}
	}
	if err != nil {
		fe := httpx.FieldErr("picture", "is invalid")
		return pictureSaveResult{fieldErr: &fe}
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, _ := io.ReadFull(file, buf)
	mimeType := http.DetectContentType(buf[:n])

	filename, saveErr := h.store.Save(ctx, mimeType, io.MultiReader(bytes.NewReader(buf[:n]), file))
	switch {
	case errors.Is(saveErr, storage.ErrUnsupportedMIME):
		fe := httpx.FieldErr("picture", "Only JPEG, PNG or WebP images are allowed")
		return pictureSaveResult{fieldErr: &fe}
	case errors.Is(saveErr, storage.ErrFileTooLarge):
		fe := httpx.FieldErr("picture", fmt.Sprintf("File is too large. Maximum allowed size is %d MB", h.maxUploadBytes/(1024*1024)))
		return pictureSaveResult{fieldErr: &fe}
	case saveErr != nil:
		fe := httpx.Err("could not save picture")
		return pictureSaveResult{fieldErr: &fe}
	}

	return pictureSaveResult{url: h.store.URL(filename)}
}

func filenameFromURL(url string) string {
	parts := strings.SplitN(url, "/uploads/", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return url
}

func (h *Handler) ok(w http.ResponseWriter, status int, data any) {
	resp, err := httpx.MarshalOK(status, data)
	if err != nil {
		h.log.Error("could not marshal ok response", slog.String("err", err.Error()))
		return
	}
	if _, err := w.Write(resp); err != nil {
		h.log.Error("could not write ok response", slog.String("err", err.Error()))
	}
}

func (h *Handler) error(w http.ResponseWriter, status int, err httpx.FieldError) {
	h.errors(w, status, []httpx.FieldError{err})
}

func (h *Handler) errors(w http.ResponseWriter, status int, errs []httpx.FieldError) {
	resp, err := httpx.MarshalError(status, errs)
	if err != nil {
		h.log.Error("could not marshal error response", slog.String("err", err.Error()))
		return
	}
	if _, err := w.Write(resp); err != nil {
		h.log.Error("could not write error response", slog.String("err", err.Error()))
	}
}
