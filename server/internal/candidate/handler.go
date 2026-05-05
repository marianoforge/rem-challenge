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
)

type Handler struct {
	log  *slog.Logger
	repo Repository
	mux  *http.ServeMux
}

func NewHandler(log *slog.Logger, repo Repository) *Handler {
	h := &Handler{
		log:  log,
		repo: repo,
		mux:  http.NewServeMux(),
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
		h.error(w, http.StatusInternalServerError, err)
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

func (r CreateRequest) Validate() []error {
	var errs []error

	if strings.TrimSpace(r.FirstName) == "" {
		errs = append(errs, fmt.Errorf("first_name is empty"))
	}
	if strings.TrimSpace(r.LastName) == "" {
		errs = append(errs, fmt.Errorf("last_name is empty"))
	}
	if strings.TrimSpace(r.Phone) == "" {
		errs = append(errs, fmt.Errorf("phone is empty"))
	}
	if strings.TrimSpace(r.Picture) == "" {
		errs = append(errs, fmt.Errorf("picture is empty"))
	}
	if !emailRegex.MatchString(r.Email) {
		errs = append(errs, fmt.Errorf("email is invalid"))
	}
	for i, s := range r.Skills {
		if strings.TrimSpace(s) == "" {
			errs = append(errs, fmt.Errorf("skills[%d] is empty", i))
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
		h.error(w, http.StatusBadRequest, err)
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		h.error(w, http.StatusBadRequest, errs...)
		return
	}

	if _, err := h.repo.FindByEmail(r.Context(), req.Email); err == nil {
		h.error(w, http.StatusBadRequest, fmt.Errorf("email already exists"))
		return
	}

	created, err := h.repo.Create(r.Context(), req.ToCandidate())
	if err != nil {
		h.error(w, http.StatusInternalServerError, err)
		return
	}

	h.ok(w, http.StatusCreated, created)
}

type UpdateRequest = CreateRequest

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if _, err := h.repo.GetByID(r.Context(), id); err != nil {
		h.error(w, http.StatusNotFound, err)
		return
	}

	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.error(w, http.StatusBadRequest, err)
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		h.error(w, http.StatusBadRequest, errs...)
		return
	}

	existing, err := h.repo.FindByEmail(r.Context(), req.Email)
	if err == nil && existing.ID != id {
		h.error(w, http.StatusBadRequest, fmt.Errorf("email already exists"))
		return
	}

	toUpdate := req.ToCandidate()
	toUpdate.ID = id

	updated, err := h.repo.Update(r.Context(), toUpdate)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			h.error(w, http.StatusNotFound, err)
			return
		}
		h.error(w, http.StatusInternalServerError, err)
		return
	}

	h.ok(w, http.StatusOK, updated)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	candidate, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		h.error(w, http.StatusNotFound, err)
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

func (h *Handler) error(w http.ResponseWriter, status int, errs ...error) {
	resp, err := httpx.MarshalError(status, errs)
	if err != nil {
		h.log.Error("could not marshal error response", slog.String("err", err.Error()))
		return
	}
	if _, err := w.Write(resp); err != nil {
		h.log.Error("could not write error response", slog.String("err", err.Error()))
	}
}
