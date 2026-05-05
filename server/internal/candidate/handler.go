package candidate

import (
	"encoding/json"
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
	log *slog.Logger
	db  *Database
	mux *http.ServeMux
}

func NewHandler(log *slog.Logger, db *Database) *Handler {
	handler := &Handler{
		log: log,
		db:  db,
		mux: http.NewServeMux(),
	}

	handler.mux.HandleFunc("GET /candidates", handler.List)
	handler.mux.HandleFunc("POST /candidates", handler.Create)
	handler.mux.HandleFunc("PATCH /candidates/{id}", handler.Update)
	handler.mux.HandleFunc("GET /candidates/{id}", handler.Get)

	return handler
}

type ListResponse struct {
	Total      int          `json:"total"`
	Candidates []*Candidate `json:"candidates"`
	Pagination struct {
		PerPage    int `json:"per_page"`
		Page       int `json:"page"`
		TotalPages int `json:"total_pages"`
	}
}

const perPage = 25

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}

	result := []*Candidate{}
	candidates := h.db.All()
	from, to := (page-1)*perPage, page*perPage
	if from < len(candidates)-1 {
		if to <= len(candidates) {
			result = candidates[from:to]
		} else {
			result = candidates[from:]
		}
	}

	resp := ListResponse{
		Total:      len(candidates),
		Candidates: result,
	}
	resp.Pagination.Page = page
	resp.Pagination.PerPage = perPage
	resp.Pagination.TotalPages = int(math.Ceil(float64(len(candidates)) / float64(perPage)))

	h.ok(w, http.StatusOK, resp)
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

	if len(strings.TrimSpace(r.FirstName)) == 0 {
		errs = append(errs, fmt.Errorf("first_name is empty"))
	}

	if len(strings.TrimSpace(r.LastName)) == 0 {
		errs = append(errs, fmt.Errorf("last_name is empty"))
	}

	if len(strings.TrimSpace(r.Phone)) == 0 {
		errs = append(errs, fmt.Errorf("phone is empty"))
	}

	if len(strings.TrimSpace(r.Picture)) == 0 {
		errs = append(errs, fmt.Errorf("picture is empty"))
	}

	if !emailRegex.MatchString(r.Email) {
		errs = append(errs, fmt.Errorf("email is invalid"))
	}

	for i, s := range r.Skills {
		if len(strings.TrimSpace(s)) == 0 {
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

	if _, err := h.db.FindByEmail(req.Email); err == nil {
		h.error(w, http.StatusBadRequest, fmt.Errorf("email already exists"))
		return
	}

	candidate := req.ToCandidate()
	h.db.Create(candidate)

	h.ok(w, http.StatusCreated, candidate)
}

type UpdateRequest = CreateRequest

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if _, err := h.db.FindByID(id); err != nil {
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

	found, err := h.db.FindByEmail(req.Email)
	if err == nil && found.ID != id {
		h.error(w, http.StatusBadRequest, fmt.Errorf("email already exists"))
		return
	}

	updated := req.ToCandidate()
	updated.ID = id
	if err := h.db.Update(updated); err != nil {
		h.error(w, http.StatusInternalServerError, err)
		return
	}

	h.ok(w, http.StatusOK, updated)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	candidate, err := h.db.FindByID(id)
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
