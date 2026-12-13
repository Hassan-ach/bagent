package domain

import (
	"errors"
	"fmt"
)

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

type ErrorCategory string

const (
	CatValidation ErrorCategory = "validation"
	CatNotFound   ErrorCategory = "not_found"
	CatConflict   ErrorCategory = "conflict"
	CatConfig     ErrorCategory = "config"
	CatIO         ErrorCategory = "io"
	CatCatalog    ErrorCategory = "catalog"
	CatAdapter    ErrorCategory = "adapter"
	CatSystem     ErrorCategory = "system"
)

type Error struct {
	Code      string         `json:"code"`
	Category  ErrorCategory  `json:"category"`
	Message   string         `json:"message"`
	Detail    string         `json:"detail,omitempty"`
	Err       error          `json:"-"`
	Retryable bool           `json:"retryable"`
	Context   map[string]any `json:"context,omitempty"`
}

var _ error = (*Error)(nil)

func New(code string, category ErrorCategory, message string) *Error {
	return &Error{Code: code, Category: category, Message: message}
}

func (e *Error) WithDetail(detail string) *Error {
	e.Detail = detail
	return e
}

func (e *Error) WithCause(err error) *Error {
	e.Err = err
	return e
}

func (e *Error) WithRetryable() *Error {
	e.Retryable = true
	return e
}

func (e *Error) WithContext(key string, value any) *Error {
	if e.Context == nil {
		e.Context = map[string]any{}
	}
	e.Context[key] = value
	return e
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Err }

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

const (
	CodeResourceNotFound    = "catalog.resource_not_found"
	CodeAdapterNotFound     = "adapter.not_found"
	CodeAdapterUnsupported  = "adapter.unsupported_feature"
	CodeCatalogDuplicateID  = "catalog.duplicate_id"
	CodeCatalogLoadFailed   = "catalog.load_failed"
	CodeInvalidManifest     = "validation.invalid_manifest"
	CodeInvalidResourceType = "validation.invalid_resource_type"
	CodeDependencyCycle     = "conflict.dependency_cycle"
	CodeVersionConflict     = "conflict.version_conflict"
	CodeManagedFileModified = "conflict.managed_file_modified"
	CodeUnmanagedCollision  = "conflict.unmanaged_file_collision"
	CodePathTraversal       = "io.path_traversal"
	CodeConfigMissing       = "config.missing"
	CodeConfigInvalid       = "config.invalid"
	CodeWriteFailed         = "io.write_failed"
	CodeReadFailed          = "io.read_failed"
	CodeHashFailed          = "io.hash_failed"
	CodeNotInstalled        = "conflict.not_installed"
	CodeUnknownSelection    = "validation.unknown_selection"
	CodeSystem              = "system.unexpected"
)

func ErrResourceNotFound(id string) *Error {
	return New(CodeResourceNotFound, CatNotFound,
		fmt.Sprintf("resource not found: %q", id)).
		WithContext("resource", id)
}

func ErrAdapterNotFound(name string) *Error {
	return New(CodeAdapterNotFound, CatNotFound,
		fmt.Sprintf("harness adapter %q is not registered; known adapters: %s", name, ""),
	).
		WithContext("harness", name)
}

func ErrAdapterUnsupported(adapter string, typ ResourceType) *Error {
	return New(CodeAdapterUnsupported, CatAdapter,
		fmt.Sprintf("adapter %q cannot render resource type %q", adapter, typ)).
		WithContext("adapter", adapter).
		WithContext("type", string(typ))
}

func ErrCatalogDuplicateID(id string) *Error {
	return New(CodeCatalogDuplicateID, CatCatalog,
		fmt.Sprintf("duplicate resource id %q in catalog", id)).
		WithContext("resource", id)
}

func NewCatalogLoadFailed(dir string, err error) *Error {
	return New(CodeCatalogLoadFailed, CatCatalog,
		fmt.Sprintf("failed to load resource at %s", dir)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", dir).
		WithRetryable()
}

func NewInvalidManifest(problems string) *Error {
	return New(CodeInvalidManifest, CatValidation,
		fmt.Sprintf("invalid manifest: %s", problems))
}

func ErrDependencyCycle(cycle []string) *Error {
	return New(CodeDependencyCycle, CatConflict,
		fmt.Sprintf("dependency cycle: %s", joinIDs(cycle, " -> "))).
		WithContext("cycle", cycle)
}

func NewVersionConflict(id, version, constraint string) *Error {
	return New(CodeVersionConflict, CatConflict,
		fmt.Sprintf("resource %q version %q does not satisfy constraint %q", id, version, constraint)).
		WithContext("resource", id).
		WithContext("version", version).
		WithContext("constraint", constraint)
}

func NewManagedFileModified(path string) *Error {
	return New(CodeManagedFileModified, CatConflict,
		fmt.Sprintf("managed file modified: %q — use --yes with a conflict policy or restore it", path)).
		WithContext("path", path)
}

func ErrNotInstalled(id string) *Error {
	return New(CodeNotInstalled, CatConflict,
		fmt.Sprintf("resource %q is not installed", id)).
		WithContext("resource", id)
}

func NewUnmanagedCollision(path string) *Error {
	return New(CodeUnmanagedCollision, CatConflict,
		fmt.Sprintf("path %q is not managed by bagent", path)).
		WithContext("path", path)
}

func NewAdapterRenderFailed(adapter string, err error) *Error {
	return New(CodeAdapterUnsupported, CatAdapter,
		fmt.Sprintf("adapter %s failed to render", adapter)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("adapter", adapter)
}

func NewConfigMissing(key string) *Error {
	return New(CodeConfigMissing, CatConfig,
		fmt.Sprintf("config %q is required", key)).
		WithContext("key", key)
}

func NewConfigInvalid(key, reason string) *Error {
	return New(CodeConfigInvalid, CatConfig,
		fmt.Sprintf("config %q is invalid: %s", key, reason)).
		WithContext("key", key)
}

func NewPathTraversal(path string, err error) *Error {
	return New(CodePathTraversal, CatIO,
		fmt.Sprintf("path %q escapes project root", path)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", path)
}

func ErrUnknownSelection(kind, name string) *Error {
	return New(CodeUnknownSelection, CatValidation,
		fmt.Sprintf("unknown %s %q", kind, name)).
		WithContext("selection", name).
		WithContext("kind", kind)
}

func ErrWriteFailed(path string, err error) *Error {
	return New(CodeWriteFailed, CatIO,
		fmt.Sprintf("failed to write %s", path)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", path).
		WithRetryable()
}

func ErrReadFailed(path string, err error) *Error {
	return New(CodeReadFailed, CatIO,
		fmt.Sprintf("failed to read %s", path)).
		WithDetail(err.Error()).
		WithCause(err).
		WithContext("path", path)
}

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
