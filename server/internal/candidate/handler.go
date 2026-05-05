package candidate

import (
	"encoding/json"
	"errors"
	"fmt"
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
	log   *slog.Logger
	repo  Repository
	store storage.PictureStore
	mux   *http.ServeMux
}

func NewHandler(log *slog.Logger, repo Repository, store storage.PictureStore) *Handler {
	h := &Handler{
		log:   log,
		repo:  repo,
		store: store,
		mux:   http.NewServeMux(),
	}

	h.mux.HandleFunc("GET /candidates", h.List)
	h.mux.HandleFunc("POST /candidates", h.Create)
	h.mux.HandleFunc("PATCH /candidates/{id}", h.Update)
	h.mux.HandleFunc("GET /candidates/{id}", h.Get)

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
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Email     string   `json:"email"`
	Phone     string   `json:"phone"`
	Picture   string   `json:"picture"`
	Skills    []string `json:"skills"`
}

var emailRegex = regexp.MustCompile(`^.+@.+\..+$`)

func (r CreateRequest) Validate() []httpx.FieldError {
	var errs []httpx.FieldError

	if strings.TrimSpace(r.FirstName) == "" {
		errs = append(errs, httpx.FieldErr("first_name", "is required"))
	}
	if strings.TrimSpace(r.LastName) == "" {
		errs = append(errs, httpx.FieldErr("last_name", "is required"))
	}
	if strings.TrimSpace(r.Phone) == "" {
		errs = append(errs, httpx.FieldErr("phone", "is required"))
	}
	if strings.TrimSpace(r.Picture) == "" {
		errs = append(errs, httpx.FieldErr("picture", "is required"))
	}
	if !emailRegex.MatchString(r.Email) {
		errs = append(errs, httpx.FieldErr("email", "is invalid"))
	}
	for i, s := range r.Skills {
		if strings.TrimSpace(s) == "" {
			errs = append(errs, httpx.FieldErr(fmt.Sprintf("skills[%d]", i), "is empty"))
		}
	}

	return errs
}

func (r CreateRequest) ToCandidate() *Candidate {
	return &Candidate{
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Email:     r.Email,
		Phone:     r.Phone,
		Picture:   r.Picture,
		Skills:    r.Skills,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.error(w, http.StatusBadRequest, httpx.Err("invalid request body"))
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		h.errors(w, http.StatusBadRequest, errs)
		return
	}

	if _, err := h.repo.FindByEmail(r.Context(), req.Email); err == nil {
		h.error(w, http.StatusBadRequest, httpx.FieldErr("email", "already exists"))
		return
	}

	created, err := h.repo.Create(r.Context(), req.ToCandidate())
	if err != nil {
		h.error(w, http.StatusInternalServerError, httpx.Err("internal server error"))
		return
	}

	h.ok(w, http.StatusCreated, created)
}

type UpdateRequest = CreateRequest

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if _, err := h.repo.GetByID(r.Context(), id); err != nil {
		h.error(w, http.StatusNotFound, httpx.Err("not found"))
		return
	}

	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.error(w, http.StatusBadRequest, httpx.Err("invalid request body"))
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		h.errors(w, http.StatusBadRequest, errs)
		return
	}

	existing, err := h.repo.FindByEmail(r.Context(), req.Email)
	if err == nil && existing.ID != id {
		h.error(w, http.StatusBadRequest, httpx.FieldErr("email", "already exists"))
		return
	}

	toUpdate := req.ToCandidate()
	toUpdate.ID = id

	updated, err := h.repo.Update(r.Context(), toUpdate)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			h.error(w, http.StatusNotFound, httpx.Err("not found"))
			return
		}
		h.error(w, http.StatusInternalServerError, httpx.Err("internal server error"))
		return
	}

	h.ok(w, http.StatusOK, updated)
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
