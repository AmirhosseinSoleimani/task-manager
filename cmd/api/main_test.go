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

func checkTasks(t *testing.T, got, want []Task) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("tasks = %+v; want %+v", got, want)
	}
}

func TestAddTask(t *testing.T) {
	// Arrange
	goTask := Task{Title: "Learn Go"}
	docker := Task{Title: "Learn Docker"}
	done := Task{Title: "Learn Git", Done: true}
	tests := []struct {
		name    string
		title   string
		tasks   []Task
		want    []Task
		wantErr error
	}{
		{
			name:    "Add to nil slice",
			title:   "Learn Go",
			tasks:   nil,
			want:    []Task{goTask},
			wantErr: nil,
		},
		{
			name:    "Add to empty slice",
			title:   "Learn Go",
			tasks:   []Task{},
			want:    []Task{goTask},
			wantErr: nil,
		},
		{
			name:    "Add to existing tasks",
			title:   "Learn Go",
			tasks:   []Task{docker},
			want:    []Task{docker, goTask},
			wantErr: nil,
		},
		{
			name:    "Title with surrounding spaces",
			title:   "  Learn Go  ",
			tasks:   []Task{},
			want:    []Task{goTask},
			wantErr: nil,
		},
		{
			name:    "Empty title",
			title:   "",
			tasks:   []Task{done},
			want:    []Task{done},
			wantErr: errEmptyTaskTitle,
		},
		{
			name:    "Whitespace-only title",
			title:   "   ",
			tasks:   []Task{done},
			want:    []Task{done},
			wantErr: errEmptyTaskTitle,
		},
		{
			name:    "Existing completed task",
			title:   "Learn Go",
			tasks:   []Task{done},
			want:    []Task{done, goTask},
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
			checkTasks(t, got, tt.want)
		})
	}
}

const (
	wantPositive  = "task number must be positive"
	wantRange     = "task number out of range"
	wantCompleted = "task is already completed"
)

func checkErrorText(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		return
	}
	if err == nil || err.Error() != want {
		t.Errorf("error = %v; want %q", err, want)
	}
}

func TestGetTaskIndex(t *testing.T) {
	tasks := []Task{{Title: "A"}, {Title: "B"}, {Title: "C"}}
	tests := []struct {
		name    string
		tasks   []Task
		number  int
		want    int
		wantErr string
	}{
		{
			name:    "first",
			tasks:   tasks,
			number:  1,
			want:    0,
			wantErr: "",
		},
		{
			name:    "middle",
			tasks:   tasks,
			number:  2,
			want:    1,
			wantErr: "",
		},
		{
			name:    "last",
			tasks:   tasks,
			number:  3,
			want:    2,
			wantErr: "",
		},
		{
			name:    "zero",
			tasks:   tasks,
			number:  0,
			want:    -1,
			wantErr: wantPositive,
		},
		{
			name:    "negative",
			tasks:   tasks,
			number:  -1,
			want:    -1,
			wantErr: wantPositive,
		},
		{
			name:    "out of range",
			tasks:   tasks,
			number:  4,
			want:    -1,
			wantErr: wantRange,
		},
		{
			name:    "empty slice",
			tasks:   []Task{},
			number:  1,
			want:    -1,
			wantErr: wantRange,
		},
		{
			name:    "nil slice",
			tasks:   nil,
			number:  1,
			want:    -1,
			wantErr: wantRange,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := slices.Clone(tt.tasks)
			got, err := getTaskIndex(input, tt.number)
			checkErrorText(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("getTaskIndex(%d) = %d; want %d", tt.number, got, tt.want)
			}
			checkTasks(t, input, tt.tasks)
		})
	}
}

func TestCompleteTask(t *testing.T) {
	a := Task{Title: "A"}
	b := Task{Title: "B"}
	c := Task{Title: "C", Done: true}
	doneA := Task{Title: "A", Done: true}
	doneB := Task{Title: "B", Done: true}
	tasks := []Task{a, c, b}
	tests := []struct {
		name    string
		tasks   []Task
		number  int
		want    []Task
		wantErr string
	}{
		{"first", tasks, 1, []Task{doneA, c, b}, ""},
		{"last", tasks, 3, []Task{a, c, doneB}, ""},
		{"only middle changes", []Task{a, b, c}, 2, []Task{a, doneB, c}, ""},
		{"already completed", tasks, 2, tasks, wantCompleted},
		{"zero", tasks, 0, tasks, wantPositive},
		{"negative", tasks, -1, tasks, wantPositive},
		{"out of range", tasks, 4, tasks, wantRange},
		{"empty slice", []Task{}, 1, []Task{}, wantRange},
		{"nil slice", nil, 1, nil, wantRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := slices.Clone(tt.tasks)
			err := completeTask(input, tt.number)
			checkErrorText(t, err, tt.wantErr)
			checkTasks(t, input, tt.want)
		})
	}
}

func TestDeleteTask(t *testing.T) {
	a := Task{Title: "A"}
	b := Task{Title: "B", Done: true}
	c := Task{Title: "C"}
	tasks := []Task{a, b, c}
	tests := []struct {
		name    string
		tasks   []Task
		number  int
		want    []Task
		wantErr string
	}{
		{"first preserves completed task", tasks, 1, []Task{b, c}, ""},
		{"middle preserves order", tasks, 2, []Task{a, c}, ""},
		{"last", tasks, 3, []Task{a, b}, ""},
		{"only task", []Task{a}, 1, []Task{}, ""},
		{"zero", tasks, 0, tasks, wantPositive},
		{"negative", tasks, -1, tasks, wantPositive},
		{"out of range", tasks, 4, tasks, wantRange},
		{"empty slice", []Task{}, 1, []Task{}, wantRange},
		{"nil slice", nil, 1, nil, wantRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := slices.Clone(tt.tasks)
			got, err := deleteTask(input, tt.number)
			checkErrorText(t, err, tt.wantErr)
			checkTasks(t, got, tt.want)
			if tt.wantErr != "" {
				checkTasks(t, input, tt.tasks)
			}
		})
	}
}

func TestEditTask(t *testing.T) {
	a := Task{Title: "A"}
	b := Task{Title: "B", Done: true}
	c := Task{Title: "C"}
	tasks := []Task{a, b, c}
	renamed := Task{Title: "Learn Go"}
	tests := []struct {
		name    string
		tasks   []Task
		number  int
		title   string
		want    []Task
		wantErr string
	}{
		{"first", tasks, 1, "Learn Go", []Task{renamed, b, c}, ""},
		{"last", tasks, 3, "Learn Go", []Task{a, b, renamed}, ""},
		{"preserve done", tasks, 2, "New", []Task{a, {Title: "New", Done: true}, c}, ""},
		{"trim edges", tasks, 1, "\t Learn Go  ", []Task{renamed, b, c}, ""},
		{"internal spaces", tasks, 3, "Learn  Go", []Task{a, b, {Title: "Learn  Go"}}, ""},
		{"empty title", tasks, 2, "", tasks, errEmptyTaskTitle.Error()},
		{"whitespace only", tasks, 1, " \t\n", tasks, errEmptyTaskTitle.Error()},
		{"zero", tasks, 0, "New", tasks, wantPositive},
		{"negative", tasks, -1, "New", tasks, wantPositive},
		{"out of range", tasks, 4, "New", tasks, wantRange},
		{"empty slice", []Task{}, 1, "New", []Task{}, wantRange},
		{"nil slice", nil, 1, "New", nil, wantRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := slices.Clone(tt.tasks)
			err := editTask(input, tt.number, tt.title)
			if tt.wantErr == errEmptyTaskTitle.Error() {
				if !errors.Is(err, errEmptyTaskTitle) {
					t.Errorf("editTask(%d, %q) error = %v; want errEmptyTaskTitle", tt.number, tt.title, err)
				}
			} else {
				checkErrorText(t, err, tt.wantErr)
			}
			checkTasks(t, input, tt.want)
		})
	}
}
