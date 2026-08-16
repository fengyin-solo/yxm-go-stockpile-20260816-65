package validator

import "testing"

func TestCreateWarehouseValidate(t *testing.T) {
	ve := CreateWarehouseRequest{Name: ""}.Validate()
	if !ve.HasErrors() {
		t.Error("empty name should fail")
	}
	ve = CreateWarehouseRequest{Name: "  Warehouse A  "}.Validate()
	if ve.HasErrors() {
		t.Errorf("unexpected errors: %v", ve)
	}
}

func TestTrimSpace(t *testing.T) {
	cases := []struct {
		input, want string
	}{
		{"  hello  ", "hello"},
		{"\ttab\n", "tab"},
		{"  ", ""},
		{"no-space", "no-space"},
	}
	for _, c := range cases {
		got := trimSpace(c.input)
		if got != c.want {
			t.Errorf("trimSpace(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}
