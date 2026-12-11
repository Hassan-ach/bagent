package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors for errors.Is checks across package boundaries.
var (
	ErrNotFound            = errors.New("resource not found")
	ErrInvalidResourceType = errors.New("invalid resource type")
	ErrInvalidManifest     = errors.New("invalid manifest")
	ErrCycle               = errors.New("dependency cycle")
	ErrVersionConflict     = errors.New("version conflict")
	ErrManagedFileModified = errors.New("managed file modified")
	ErrUnmanagedCollision  = errors.New("unmanaged file collision")
	ErrUnsupportedFeature  = errors.New("unsupported feature")
	ErrPathTraversal       = errors.New("path escapes project root")
	ErrConflict            = errors.New("installation conflict")
)

// ErrorCategory classifies an error so callers and the CLI can decide how to
// format it and what exit code to use.
type ErrorCategory string

const (
	CatValidation ErrorCategory = "validation"   // bad input: manifest, flag, config
	CatNotFound   ErrorCategory = "not_found"    // resource, adapter, file missing
	CatConflict   ErrorCategory = "conflict"     // managed file conflict, dependency cycle
	CatConfig     ErrorCategory = "config"       // user configuration problem
	CatIO         ErrorCategory = "io"           // filesystem, network, hash failure
	CatCatalog    ErrorCategory = "catalog"      // catalog load/search/validation problem
	CatAdapter    ErrorCategory = "adapter"      // harness render problem
	CatSystem     ErrorCategory = "system"       // unexpected internal failure
)

// Error is a structured bagent error. It carries a stable code, a
// user-facing message, optional technical detail, and context for structured
// logging. Zero value is valid but not useful; use New or the helpers below.
type Error struct {
	Code      string            `json:"code"`
	Category  ErrorCategory     `json:"category"`
	Message   string            `json:"message"`     // what happened + what to do
	Detail    string            `json:"detail,omitempty"` // technical detail for --debug
	Err       error             `json:"-"`            // wrapped cause
	Retryable bool              `json:"retryable"`    // whether retrying may succeed
	Context   map[string]any    `json:"context,omitempty"` // resource id, path, harness, etc.
}

var _ error = (*Error)(nil)

// New builds a structured error from a code, category, and message.
func New(code string, category ErrorCategory, message string) *Error {
	return &Error{Code: code, Category: category, Message: message}
}

// WithDetail attaches technical detail for debug output.
func (e *Error) WithDetail(detail string) *Error {
	e.Detail = detail
	return e
}

// WithCause wraps an underlying error and returns e for chaining.
func (e *Error) WithCause(err error) *Error {
	e.Err = err
	return e
}

// WithRetryable marks the error as retryable and returns e.
func (e *Error) WithRetryable() *Error {
	e.Retryable = true
	return e
}

// WithContext adds a single context key/value and returns e.
func (e *Error) WithContext(key string, value any) *Error {
	if e.Context == nil {
		e.Context = map[string]any{}
	}
	e.Context[key] = value
	return e
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap allows errors.Is and errors.As to reach the wrapped cause.
func (e *Error) Unwrap() error { return e.Err }

// Is matches against sentinel errors for backward-compatible checks.
func (e *Error) Is(target error) bool {
	if e.Err != nil {
		if errors.Is(e.Err, target) {
			return true
		}
	}
	switch target {
	case ErrNotFound:
		return e.Category == CatNotFound
	case ErrInvalidResourceType:
		return e.Category == CatValidation
	case ErrInvalidManifest:
		return e.Category == CatValidation
	case ErrCycle:
		return e.Category == CatConflict
	case ErrVersionConflict:
		return e.Category == CatConflict
	case ErrManagedFileModified:
		return e.Category == CatConflict
	case ErrUnmanagedCollision:
		return e.Category == CatConflict
	case ErrUnsupportedFeature:
		return e.Category == CatAdapter
	case ErrPathTraversal:
		return e.Category == CatIO
	case ErrConflict:
		return e.Category == CatConflict
	}
	return false
}

// format codes are stable across versions so callers can match on them.
const (
	CodeResourceNotFound      = "catalog.resource_not_found"
	CodeAdapterNotFound       = "adapter.not_found"
	CodeAdapterUnsupported    = "adapter.unsupported_feature"
	CodeCatalogDuplicateID    = "catalog.duplicate_id"
	CodeCatalogLoadFailed     = "catalog.load_failed"
	CodeInvalidManifest       = "validation.invalid_manifest"
	CodeInvalidResourceType   = "validation.invalid_resource_type"
	CodeDependencyCycle       = "conflict.dependency_cycle"
	CodeVersionConflict       = "conflict.version_conflict"
	CodeManagedFileModified   = "conflict.managed_file_modified"
	CodeUnmanagedCollision    = "conflict.unmanaged_file_collision"
	CodePathTraversal         = "io.path_traversal"
	CodeConfigMissing         = "config.missing"
	CodeConfigInvalid         = "config.invalid"
	CodeWriteFailed           = "io.write_failed"
	CodeReadFailed            = "io.read_failed"
	CodeHashFailed            = "io.hash_failed"
	CodeNotInstalled          = "conflict.not_installed"
	CodeUnknownSelection      = "validation.unknown_selection"
	CodeSystem                = "system.unexpected"
)

// helpers produce structured errors for common situations.

// ErrResourceNotFound returns a not-found error for a resource id.
func ErrResourceNotFound(id string) *Error {
	return New(CodeResourceNotFound, CatNotFound,
		fmt.Sprintf("resource not found: %q", id)).
		WithContext("resource", id)
}

// ErrAdapterNotFound returns a not-found error for a harness adapter.
func ErrAdapterNotFound(name string) *Error {
	return New(CodeAdapterNotFound, CatNotFound,
		fmt.Sprintf("harness adapter %q is not registered; known adapters: %s", name, ""),
	).
		WithContext("harness", name)
}

// ErrAdapterUnsupported reports that an adapter cannot render a resource type.
func ErrAdapterUnsupported(adapter string, typ ResourceType) *Error {
	return New(CodeAdapterUnsupported, CatAdapter,
		fmt.Sprintf("adapter %q cannot render resource type %q", adapter, typ)).
		WithContext("adapter", adapter).
		WithContext("type", string(typ))
}

// ErrCatalogDuplicateID reports a duplicate resource id in a catalog.
func ErrCatalogDuplicateID(id string) *Error {
	return New(CodeCatalogDuplicateID, CatCatalog,
		fmt.Sprintf("duplicate resource id %q in catalog", id)).
		WithContext("resource", id)
}

// NewCatalogLoadFailed reports that a catalog resource failed to load.
func NewCatalogLoadFailed(dir string, err error) *Error {
	return New(CodeCatalogLoadFailed, CatCatalog,
		fmt.Sprintf("failed to load resource at %s", dir)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", dir).
		WithRetryable()
}

// NewInvalidManifest reports that a manifest failed validation.
func NewInvalidManifest(problems string) *Error {
	return New(CodeInvalidManifest, CatValidation,
		fmt.Sprintf("invalid manifest: %s", problems))
}

// ErrDependencyCycle reports a circular dependency.
func ErrDependencyCycle(cycle []string) *Error {
	return New(CodeDependencyCycle, CatConflict,
		fmt.Sprintf("dependency cycle: %s", joinIDs(cycle, " -> "))).
		WithContext("cycle", cycle)
}

// NewVersionConflict reports a version constraint mismatch.
func NewVersionConflict(id, version, constraint string) *Error {
	return New(CodeVersionConflict, CatConflict,
		fmt.Sprintf("resource %q version %q does not satisfy constraint %q", id, version, constraint)).
		WithContext("resource", id).
		WithContext("version", version).
		WithContext("constraint", constraint)
}

// NewManagedFileModified reports that a managed file was edited by the user.
func NewManagedFileModified(path string) *Error {
	return New(CodeManagedFileModified, CatConflict,
		fmt.Sprintf("managed file modified: %q — use --yes with a conflict policy or restore it", path)).
		WithContext("path", path)
}

// ErrNotInstalled reports that a resource is not installed in the project.
func ErrNotInstalled(id string) *Error {
	return New(CodeNotInstalled, CatConflict,
		fmt.Sprintf("resource %q is not installed", id)).
		WithContext("resource", id)
}

// NewUnmanagedCollision reports that a path is not managed by bagent.
func NewUnmanagedCollision(path string) *Error {
	return New(CodeUnmanagedCollision, CatConflict,
		fmt.Sprintf("path %q is not managed by bagent", path)).
		WithContext("path", path)
}

// NewAdapterRenderFailed reports that an adapter failed to render a resource.
func NewAdapterRenderFailed(adapter string, err error) *Error {
	return New(CodeAdapterUnsupported, CatAdapter,
		fmt.Sprintf("adapter %s failed to render", adapter)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("adapter", adapter)
}

// NewConfigMissing reports that a required config value is missing.
func NewConfigMissing(key string) *Error {
	return New(CodeConfigMissing, CatConfig,
		fmt.Sprintf("config %q is required", key)).
		WithContext("key", key)
}

// NewConfigInvalid reports that a config value is invalid.
func NewConfigInvalid(key, reason string) *Error {
	return New(CodeConfigInvalid, CatConfig,
		fmt.Sprintf("config %q is invalid: %s", key, reason)).
		WithContext("key", key)
}

// NewPathTraversal reports a path traversal attempt.
func NewPathTraversal(path string, err error) *Error {
	return New(CodePathTraversal, CatIO,
		fmt.Sprintf("path %q escapes project root", path)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", path)
}

// ErrUnknownSelection reports an unknown facet or profile name.
func ErrUnknownSelection(kind, name string) *Error {
	return New(CodeUnknownSelection, CatValidation,
		fmt.Sprintf("unknown %s %q", kind, name)).
		WithContext("selection", name).
		WithContext("kind", kind)
}

// ErrWriteFailed wraps a filesystem write failure.
func ErrWriteFailed(path string, err error) *Error {
	return New(CodeWriteFailed, CatIO,
		fmt.Sprintf("failed to write %s", path)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", path).
		WithRetryable()
}

// ErrReadFailed wraps a filesystem read failure.
func ErrReadFailed(path string, err error) *Error {
	return New(CodeReadFailed, CatIO,
		fmt.Sprintf("failed to read %s", path)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", path)
}

// joinIDs joins a slice of strings with sep.
func joinIDs(ids []string, sep string) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += sep
		}
		out += id
	}
	return out
}
