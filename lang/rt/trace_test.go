package rt

import "testing"

// Go's names for what it was given come back as the program's own.
func TestCalled(t *testing.T) {
	for given, want := range map[string]string{
		"main.boom": "boom", "main.main.func1.2": "main", "main.m1__parse": "parse",
		"main.sum__OptionKind[...]": "sum", "main.loop__even__odd": "even or odd", "main.first[go.shape.int64]": "first",
	} {
		if got := called(given); got != want {
			t.Errorf("called(%q) = %q, want %q", given, got, want)
		}
	}
}
