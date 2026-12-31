package cli

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Hassan-ach/bagent/internal/tui"
)

func TestInitWizardMovesBothWays(t *testing.T) {
	w := &initWizard{}
	for _, title := range []string{"harness", "language", "strategy"} {
		w.add(title, namedItems([]string{"a"}, nil))
	}
	if w.steps[0].Back || !w.steps[1].Back || !w.steps[0].Next {
		t.Fatal("only the first step has nothing before it")
	}
	var seen []string
	moves := []error{nil, tui.ErrBack, nil, nil, nil}
	pick := func(s *tui.Selector) error {
		seen = append(seen, s.Title)
		next := moves[0]
		moves = moves[1:]
		return next
	}
	if err := w.run(pick); err != nil {
		t.Fatal(err)
	}
	// Back from the final question lands on the last step.
	moves = []error{tui.ErrAborted}
	if err := w.run(pick); !errors.Is(err, tui.ErrAborted) {
		t.Fatal(err)
	}
	want := []string{"harness", "language", "harness", "language", "strategy", "strategy"}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("seen %v", seen)
	}
}
