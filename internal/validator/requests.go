package validator

// CreateWarehouseRequest is the payload for creating a warehouse.
type CreateWarehouseRequest struct {
	Name        string `json:"name"`
	Location    string `json:"location,omitempty"`
	Description string `json:"description,omitempty"`
	Capacity    *int   `json:"capacity,omitempty"`
}

// Validate checks the request and returns any errors.
func (r CreateWarehouseRequest) Validate() (ve ValidationErrors) {
	if r.Name = trimSpace(r.Name); r.Name == "" {
		ve = append(ve, ValidationError{Field: "name", Message: "required"})
	}
	return ve
}

func trimSpace(s string) string {
	i, j := 0, len(s)-1
	for i <= j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	for j >= i && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
		j--
	}
	if i > j {
		return ""
	}
	return s[i : j+1]
}

// ValidationError represents a single field validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors holds multiple field-level validation errors.
type ValidationErrors []ValidationError

// HasErrors reports whether any validation errors were collected.
func (ve ValidationErrors) HasErrors() bool { return len(ve) > 0 }
