package main

import (
	"errors"
	"testing"
)

func TestValidateTaskTitle(t *testing.T) {
	// Arrange
	tests := []struct {
		name    string
		title   string
		want    string
		wantErr error
	}{
		{
			name:    "valid title",
			title:   "Learn Go",
			want:    "Learn Go",
			wantErr: nil,
		},
		{
			name:    "title with surrounding spaces",
			title:   "  Learn Go  ",
			want:    "Learn Go",
			wantErr: nil,
		},
		{
			name:    "title with internal spaces",
			title:   "Learn  Go",
			want:    "Learn  Go",
			wantErr: nil,
		},
		{
			name:    "empty title",
			title:   "",
			want:    "",
			wantErr: errEmptyTaskTitle,
		},
		{
			name:    "whitespace only",
			title:   "   ",
			want:    "",
			wantErr: errEmptyTaskTitle,
		},
		{
			name:    "tab and newline",
			title:   "\t\n",
			want:    "",
			wantErr: errEmptyTaskTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got, err := validateTaskTitle(tt.title)

			//Asert
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("validateTaskTitle(%q) error = %v; want %v", tt.title, err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("validateTaskTitle(%q) = %q; want %q", tt.title, got, tt.want)
			}

		})
	}
}
