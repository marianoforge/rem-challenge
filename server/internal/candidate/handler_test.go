package candidate

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/remotely-works/frontend-challenge/server/internal/storage"
)

type mockRepo struct {
	listFn        func(ctx context.Context, page, perPage int) ([]*Candidate, int, error)
	getByIDFn     func(ctx context.Context, id int) (*Candidate, error)
	findByEmailFn func(ctx context.Context, email string) (*Candidate, error)
	createFn      func(ctx context.Context, c *Candidate) (*Candidate, error)
	updateFn      func(ctx context.Context, c *Candidate) (*Candidate, error)
	deleteFn      func(ctx context.Context, id int) error
}

func (m *mockRepo) List(ctx context.Context, page, perPage int) ([]*Candidate, int, error) {
	if m.listFn != nil {
		return m.listFn(ctx, page, perPage)
	}
	return []*Candidate{}, 0, nil
}

func (m *mockRepo) GetByID(ctx context.Context, id int) (*Candidate, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, ErrNotFound
}

func (m *mockRepo) FindByEmail(ctx context.Context, email string) (*Candidate, error) {
	if m.findByEmailFn != nil {
		return m.findByEmailFn(ctx, email)
	}
	return nil, ErrNotFound
}

func (m *mockRepo) Create(ctx context.Context, c *Candidate) (*Candidate, error) {
	if m.createFn != nil {
		return m.createFn(ctx, c)
	}
	c.ID = 1
	return c, nil
}

func (m *mockRepo) Update(ctx context.Context, c *Candidate) (*Candidate, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, c)
	}
	return c, nil
}

func (m *mockRepo) Delete(ctx context.Context, id int) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

type mockStore struct{}

func (m *mockStore) Save(_ context.Context, _ string, _ io.Reader) (string, error) {
	return "uuid.jpg", nil
}

func (m *mockStore) Delete(_ context.Context, _ string) error { return nil }

func (m *mockStore) URL(filename string) string {
	return "http://test/uploads/" + filename
}

var _ storage.PictureStore = &mockStore{}

func newTestHandler(repo Repository) *Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewHandler(log, repo, &mockStore{}, 5<<20)
}

func fakeJPEG() []byte {
	data := make([]byte, 64)
	data[0], data[1], data[2] = 0xff, 0xd8, 0xff
	return data
}

func multipartReq(t *testing.T, method, url string, fields map[string]string, withFile bool) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	if withFile {
		fw, _ := w.CreateFormFile("picture", "test.jpg")
		_, _ = fw.Write(fakeJPEG())
	}
	_ = w.Close()
	req := httptest.NewRequest(method, url, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func bodyStatus(t *testing.T, body []byte) int {
	t.Helper()
	var resp struct {
		Status int `json:"status"`
	}
	_ = json.Unmarshal(body, &resp)
	return resp.Status
}

func TestList(t *testing.T) {
	repo := &mockRepo{
		listFn: func(_ context.Context, page, perPage int) ([]*Candidate, int, error) {
			return []*Candidate{{ID: 1, FirstName: "Jane"}}, 1, nil
		},
	}
	h := newTestHandler(repo)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/candidates?page=1", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp struct {
		Data ListResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Data.Total != 1 {
		t.Errorf("expected total 1, got %d", resp.Data.Total)
	}
}

func TestGet(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		repo := &mockRepo{
			getByIDFn: func(_ context.Context, id int) (*Candidate, error) {
				return &Candidate{ID: id, FirstName: "Jane"}, nil
			},
		}
		rec := httptest.NewRecorder()
		newTestHandler(repo).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/candidates/1", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("not found", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newTestHandler(&mockRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/candidates/99", nil))
		if rec.Code != http.StatusOK || bodyStatus(t, rec.Body.Bytes()) != http.StatusNotFound {
			t.Errorf("expected body status 404, got %d / %d", rec.Code, bodyStatus(t, rec.Body.Bytes()))
		}
	})
}

func TestCreate(t *testing.T) {
	validFields := map[string]string{
		"first_name": "Jane",
		"last_name":  "Doe",
		"email":      "jane@example.com",
		"phone":      "555-1234",
	}

	t.Run("created", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newTestHandler(&mockRepo{}).ServeHTTP(rec, multipartReq(t, http.MethodPost, "/candidates", validFields, true))
		if bodyStatus(t, rec.Body.Bytes()) != http.StatusCreated {
			t.Errorf("expected body status 201, body: %s", rec.Body.String())
		}
	})

	t.Run("missing picture", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newTestHandler(&mockRepo{}).ServeHTTP(rec, multipartReq(t, http.MethodPost, "/candidates", validFields, false))
		if bodyStatus(t, rec.Body.Bytes()) != http.StatusBadRequest {
			t.Errorf("expected body status 400, body: %s", rec.Body.String())
		}
	})

	t.Run("validation error", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newTestHandler(&mockRepo{}).ServeHTTP(rec, multipartReq(t, http.MethodPost, "/candidates", map[string]string{}, true))
		if bodyStatus(t, rec.Body.Bytes()) != http.StatusBadRequest {
			t.Errorf("expected body status 400, body: %s", rec.Body.String())
		}
	})

	t.Run("email conflict", func(t *testing.T) {
		repo := &mockRepo{
			findByEmailFn: func(_ context.Context, _ string) (*Candidate, error) {
				return &Candidate{ID: 99}, nil
			},
		}
		rec := httptest.NewRecorder()
		newTestHandler(repo).ServeHTTP(rec, multipartReq(t, http.MethodPost, "/candidates", validFields, true))
		if bodyStatus(t, rec.Body.Bytes()) != http.StatusBadRequest {
			t.Errorf("expected body status 400, body: %s", rec.Body.String())
		}
	})
}

func TestUpdate(t *testing.T) {
	validFields := map[string]string{
		"first_name": "Jane",
		"last_name":  "Doe",
		"email":      "jane@example.com",
		"phone":      "555-1234",
	}

	t.Run("updated", func(t *testing.T) {
		repo := &mockRepo{
			getByIDFn: func(_ context.Context, id int) (*Candidate, error) {
				return &Candidate{ID: id, Picture: "http://test/uploads/old.jpg"}, nil
			},
		}
		rec := httptest.NewRecorder()
		newTestHandler(repo).ServeHTTP(rec, multipartReq(t, http.MethodPatch, "/candidates/1", validFields, false))
		if bodyStatus(t, rec.Body.Bytes()) != http.StatusOK {
			t.Errorf("expected body status 200, body: %s", rec.Body.String())
		}
	})

	t.Run("not found", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newTestHandler(&mockRepo{}).ServeHTTP(rec, multipartReq(t, http.MethodPatch, "/candidates/99", validFields, false))
		if bodyStatus(t, rec.Body.Bytes()) != http.StatusNotFound {
			t.Errorf("expected body status 404, body: %s", rec.Body.String())
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("deleted", func(t *testing.T) {
		repo := &mockRepo{
			getByIDFn: func(_ context.Context, id int) (*Candidate, error) {
				return &Candidate{ID: id, Picture: "http://test/uploads/old.jpg"}, nil
			},
		}
		rec := httptest.NewRecorder()
		newTestHandler(repo).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/candidates/1", nil))
		if rec.Code != http.StatusNoContent {
			t.Errorf("expected 204, got %d", rec.Code)
		}
	})

	t.Run("not found", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newTestHandler(&mockRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/candidates/99", nil))
		if bodyStatus(t, rec.Body.Bytes()) != http.StatusNotFound {
			t.Errorf("expected body status 404, body: %s", rec.Body.String())
		}
	})
}
