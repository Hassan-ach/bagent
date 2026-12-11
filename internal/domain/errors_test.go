package domain

import (
	"errors"
	"io/fs"
	"testing"
)

func TestStructuredError(t *testing.T) {
	err := New(CodeResourceNotFound, CatNotFound, "resource not found: \"foo\"").
		WithContext("resource", "foo")

	if err.Code != CodeResourceNotFound {
		t.Fatalf("expected code %q, got %q", CodeResourceNotFound, err.Code)
	}
	if err.Category != CatNotFound {
		t.Fatalf("expected category %q, got %q", CatNotFound, err.Category)
	}
	if err.Message != "resource not found: \"foo\"" {
		t.Fatalf("unexpected message: %s", err.Message)
	}
	if err.Error() != "resource not found: \"foo\"" {
		t.Fatalf("unexpected Error(): %s", err.Error())
	}
	if err.Retryable {
		t.Fatalf("expected not retryable")
	}
}

func TestErrorWithCause(t *testing.T) {
	cause := fs.ErrNotExist
	err := New(CodeReadFailed, CatIO, "read failed").
		WithCause(cause)

	if !errors.Is(err, cause) {
		t.Fatalf("expected errors.Is(err, cause) to be true")
	}
	if err.Unwrap() != cause {
		t.Fatalf("expected Unwrap to return cause")
	}
}

func TestErrorIsSentinel(t *testing.T) {
	err := NewManagedFileModified("/some/path")

	if !errors.Is(err, ErrManagedFileModified) {
		t.Fatalf("expected errors.Is(err, ErrManagedFileModified) to be true")
	}
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected errors.Is(err, ErrConflict) to be true")
	}
	if errors.Is(err, ErrNotFound) {
		t.Fatalf("expected errors.Is(err, ErrNotFound) to be false")
	}
}

func TestErrorIsNotFound(t *testing.T) {
	err := ErrResourceNotFound("foo")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected errors.Is(err, ErrNotFound) to be true")
	}
	if err.Error() != `resource not found: "foo"` {
		t.Fatalf("unexpected Error(): %s", err.Error())
	}
}

func TestErrorWithDetail(t *testing.T) {
	cause := fs.ErrNotExist
	err := New(CodeReadFailed, CatIO, "read failed").
		WithDetail("file does not exist").
		WithCause(cause)

	if err.Detail != "file does not exist" {
		t.Fatalf("expected detail %q, got %q", "file does not exist", err.Detail)
	}
	if err.Error() != "read failed: file does not exist" {
		t.Fatalf("unexpected Error(): %s", err.Error())
	}
}

func TestErrorWithRetryable(t *testing.T) {
	err := New(CodeReadFailed, CatIO, "read failed").
		WithRetryable()

	if !err.Retryable {
		t.Fatalf("expected retryable")
	}
}

func TestErrorContext(t *testing.T) {
	err := New(CodeResourceNotFound, CatNotFound, "resource not found: \"foo\"").
		WithContext("resource", "foo").
		WithContext("path", "/catalog/foo")

	if err.Context["resource"] != "foo" {
		t.Fatalf("expected context resource=foo")
	}
	if err.Context["path"] != "/catalog/foo" {
		t.Fatalf("expected context path=/catalog/foo")
	}
}

func TestErrorHelpers(t *testing.T) {
	if ErrAdapterNotFound("opencode").Category != CatNotFound {
		t.Fatal("ErrAdapterNotFound category should be CatNotFound")
	}
	if ErrAdapterUnsupported("opencode", TypeSkill).Category != CatAdapter {
		t.Fatal("ErrAdapterUnsupported category should be CatAdapter")
	}
	if ErrCatalogDuplicateID("dup").Category != CatCatalog {
		t.Fatal("ErrCatalogDuplicateID category should be CatCatalog")
	}
	if NewInvalidManifest("bad").Category != CatValidation {
		t.Fatal("NewInvalidManifest category should be CatValidation")
	}
	if ErrDependencyCycle([]string{"a", "b"}).Category != CatConflict {
		t.Fatal("ErrDependencyCycle category should be CatConflict")
	}
	if NewVersionConflict("foo", "1.0.0", ">=2.0.0").Category != CatConflict {
		t.Fatal("NewVersionConflict category should be CatConflict")
	}
	if NewManagedFileModified("/x").Category != CatConflict {
		t.Fatal("NewManagedFileModified category should be CatConflict")
	}
	if ErrNotInstalled("foo").Category != CatConflict {
		t.Fatal("ErrNotInstalled category should be CatConflict")
	}
	if ErrUnknownSelection("language", "cobol").Category != CatValidation {
		t.Fatal("ErrUnknownSelection category should be CatValidation")
	}
	if ErrWriteFailed("/x", fs.ErrNotExist).Category != CatIO {
		t.Fatal("ErrWriteFailed category should be CatIO")
	}
	if !ErrWriteFailed("/x", fs.ErrNotExist).Retryable {
		t.Fatal("ErrWriteFailed should be retryable")
	}
	if ErrReadFailed("/x", fs.ErrNotExist).Category != CatIO {
		t.Fatal("ErrReadFailed category should be CatIO")
	}
	if NewUnmanagedCollision("/x").Category != CatConflict {
		t.Fatal("NewUnmanagedCollision category should be CatConflict")
	}
}

func TestErrorZeroValue(t *testing.T) {
	var err Error
	if err.Error() != "" {
		t.Fatalf("expected empty Error() for zero value, got %q", err.Error())
	}
	if err.Unwrap() != nil {
		t.Fatal("expected nil Unwrap for zero value")
	}
}
