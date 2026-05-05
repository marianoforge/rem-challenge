package candidate

import (
	"testing"
)

func TestValidate(t *testing.T) {
	base := CreateRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Phone:     "555-1234",
	}

	cp := func(r CreateRequest, fn func(*CreateRequest)) CreateRequest {
		fn(&r)
		return r
	}

	tests := []struct {
		name      string
		input     CreateRequest
		wantField string
	}{
		{name: "valid", input: base},
		{name: "empty first_name", input: cp(base, func(r *CreateRequest) { r.FirstName = "  " }), wantField: "first_name"},
		{name: "empty last_name", input: cp(base, func(r *CreateRequest) { r.LastName = "" }), wantField: "last_name"},
		{name: "empty phone", input: cp(base, func(r *CreateRequest) { r.Phone = "" }), wantField: "phone"},
		{name: "invalid email - no at", input: cp(base, func(r *CreateRequest) { r.Email = "notanemail" }), wantField: "email"},
		{name: "invalid email - empty", input: cp(base, func(r *CreateRequest) { r.Email = "" }), wantField: "email"},
		{name: "empty skill", input: cp(base, func(r *CreateRequest) { r.Skills = []string{"Go", " "} }), wantField: "skills[1]"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			errs := tc.input.Validate()

			if tc.wantField == "" {
				if len(errs) != 0 {
					t.Errorf("expected no errors, got %v", errs)
				}
				return
			}

			for _, e := range errs {
				if e.Field == tc.wantField {
					return
				}
			}
			t.Errorf("expected error for field %q, got %v", tc.wantField, errs)
		})
	}
}

func TestValidate_MultipleErrors(t *testing.T) {
	errs := CreateRequest{}.Validate()
	if len(errs) < 4 {
		t.Errorf("expected at least 4 errors for empty input, got %d: %v", len(errs), errs)
	}
}
