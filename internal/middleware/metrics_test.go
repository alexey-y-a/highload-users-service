package middleware

import (
	"testing"
)

func TestPathLabel(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "users_collection",
			path: "/api/users",
			want: "/api/users",
		},
		{
			name: "user_by_id",
			path: "/api/users/42",
			want: "/api/users/{id}",
		},
		{
			name: "healthz",
			path: "/healthz",
			want: "/healthz",
		},
		{
			name: "metrics",
			path: "/metrics",
			want: "/metrics",
		},
		{
			name: "export",
			path: "/api/users/export",
			want: "/api/users/export",
		},
		{
			name: "invalid_id",
			path: "/api/users/abc",
			want: "unknown",
		},
		{
			name: "unknown_path",
			path: "/unknown",
			want: "unknown",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := pathLabel(test.path)
			if got != test.want {
				t.Fatalf("pathLabel(%q) = %q, want %q", test.path, got, test.want)
			}
		})
	}
}
