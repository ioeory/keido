package storage_test

import (
	"testing"

	"github.com/keido/keido/api/internal/storage"
)

func TestMediaURL(t *testing.T) {
	tests := []struct {
		key, publicURL, publicBase, want string
	}{
		{"2026/06/a.png", "", "", "/media/2026/06/a.png"},
		{"/2026/06/a.png", "", "", "/media/2026/06/a.png"},
		{"2026/06/a.png", "https://keido.example.com", "", "https://keido.example.com/media/2026/06/a.png"},
		{"2026/06/a.png", "", "https://cdn.example.com/bucket", "https://cdn.example.com/bucket/2026/06/a.png"},
	}
	for _, tc := range tests {
		got := storage.MediaURL(tc.key, tc.publicURL, tc.publicBase)
		if got != tc.want {
			t.Errorf("MediaURL(%q, %q, %q) = %q, want %q", tc.key, tc.publicURL, tc.publicBase, got, tc.want)
		}
	}
}
