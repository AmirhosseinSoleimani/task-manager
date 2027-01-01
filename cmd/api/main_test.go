package main

import (
	"errors"
	"slices"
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

func TestAddTask(t *testing.T) {
	// Arrange
	tests := []struct {
		name    string
		title   string
		tasks   []Task
		want    []Task
		wantErr error
	}{
		{
			name:  "Add to nil slice",
			title: "Learn Go",
			tasks: nil,
			want: []Task{
				{Title: "Learn Go"},
			},
			wantErr: nil,
		},
		{
			name:  "Add to empty slice",
			title: "Learn Go",
			tasks: []Task{},
			want: []Task{
				{Title: "Learn Go"},
			},
			wantErr: nil,
		},
		{
			name:  "Add to existing tasks",
			title: "Learn Go",
			tasks: []Task{
				{
					Title: "Learn Go",
				},
			},
			want: []Task{
				{Title: "Learn Go"},
				{Title: "Learn Go"},
			},
			wantErr: nil,
		},
		{
			name:  "Title with surrounding spaces",
			title: "  Learn Go  ",
			tasks: []Task{},
			want: []Task{
				{Title: "Learn Go"},
			},
			wantErr: nil,
		},
		{
			name:  "Empty title",
			title: "",
			tasks: []Task{
				{
					Title: "Learn Docker",
					Done:  true,
				},
			},
			want: []Task{
				{
					Title: "Learn Docker",
					Done:  true,
				},
			},
			wantErr: errEmptyTaskTitle,
		},
		{
			name:    "Whitespace-only title",
			title:   "   ",
			tasks:   []Task{},
			want:    []Task{},
			wantErr: errEmptyTaskTitle,
		},
		{
			name:  "Existing completed task",
			title: "Learn Go",
			tasks: []Task{
				{
					Title: "Learn Docker",
					Done:  true,
				},
			},
			want: []Task{
				{
					Title: "Learn Docker",
					Done:  true,
				},
				{
					Title: "Learn Go",
				},
			},
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got, err := addTask(tt.tasks, tt.title)

			//Assert
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("addTask(%q) error = %v; want %v", tt.title, err, tt.wantErr)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("addTask(%q) = %+v; want %+v", tt.title, got, tt.want)
			}

		})
	}
}
