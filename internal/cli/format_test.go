package cli

import "testing"

func TestShortID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{
			name: "uuid returns first eight characters",
			id:   "550e8400-e29b-41d4-a716-446655440000",
			want: "550e8400",
		},
		{
			name: "short value is returned unchanged",
			id:   "1234567",
			want: "1234567",
		},
		{
			name: "whitespace is trimmed",
			id:   "  12345678-0000-0000-0000-000000000000  ",
			want: "12345678",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := shortID(tc.id); got != tc.want {
				t.Fatalf("shortID(%q) = %q, want %q", tc.id, got, tc.want)
			}
		})
	}
}
