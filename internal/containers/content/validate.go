package content

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func validate(dir string, l *Lesson) error {
	var errs []error

	if l.Title == "" {
		errs = append(errs, errors.New("no title"))
	}

	errs = append(errs, validateKind(l)...)
	errs = append(errs, validateFiles(l)...)

	for _, links := range [][]Link{l.Sources, l.RealCode, l.References} {
		for _, k := range links {
			if k.Title == "" || !strings.HasPrefix(k.URL, "https://") && !isLessonLink(k, l.References) {
				errs = append(errs, fmt.Errorf("link %q needs a title and an https URL", k.URL))
			}
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}

	return nil
}

// isLessonLink reports whether k is a further-reading link to another lesson
// of the course, "#/chapter/lesson".
func isLessonLink(k Link, references []Link) bool {
	return strings.HasPrefix(k.URL, "#/") && slices.Contains(references, k)
}

func validateKind(l *Lesson) []error {
	var errs []error

	switch l.Kind {
	case KindText:
		if l.HasCode() {
			errs = append(errs, errors.New("text lesson has code"))
		}
	case KindExample, KindExercise:
		if !slices.ContainsFunc(l.Files, func(f File) bool { return f.Editable }) {
			errs = append(errs, errors.New("no editable .go file in code/"))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown kind %q", l.Kind))
	}

	return append(errs, validateExpect(l)...)
}

// validateExpect checks the expectation, exit status and reason of a lesson.
func validateExpect(l *Lesson) []error {
	var errs []error

	switch l.Expect {
	case ExpectRuns, ExpectBuildError:
	case ExpectTestsPass, ExpectTestsBuildError:
		if l.Kind != KindExercise {
			errs = append(errs, fmt.Errorf("only an exercise has tests, which expect %q is about", l.Expect))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown expect %q", l.Expect))
	}

	switch {
	case (l.Expect != ExpectRuns || l.ExitCode != 0) && l.Kind == KindText:
		errs = append(errs, errors.New("a text lesson has no code to expect anything of"))
	case l.ExitCode < 0 || l.ExitCode > 125:
		errs = append(errs, fmt.Errorf("exitCode %d is not a program's exit status", l.ExitCode))
	case l.ExitCode != 0 && l.Expect == ExpectBuildError:
		errs = append(errs, errors.New("code that does not build has no exit status"))
	}

	if l.Race && l.Kind != KindExercise {
		errs = append(errs, errors.New("only an exercise has tests to run with the race detector"))
	}

	if special := l.Expect != ExpectRuns || l.ExitCode != 0; special != (l.Reason != "") {
		errs = append(errs, errors.New("expect and a non-zero exitCode need a reason, and a reason needs one of them"))
	}

	return errs
}

func validateFiles(l *Lesson) []error {
	var errs []error

	hasTests := slices.ContainsFunc(l.Files, func(f File) bool { return strings.HasSuffix(f.Name, "_test.go") })
	if l.Kind == KindExercise && !hasTests {
		errs = append(errs, errors.New("exercise has no tests in code/"))
	}

	if l.Kind == KindExercise && len(l.Solution) == 0 {
		errs = append(errs, errors.New("exercise has no solution/"))
	}

	for _, s := range l.Solution {
		i := slices.IndexFunc(l.Files, func(f File) bool { return f.Name == s.Name })
		if i < 0 || !l.Files[i].Editable {
			errs = append(errs, fmt.Errorf("solution/%s does not replace an editable file", s.Name))
		}
	}

	return errs
}
