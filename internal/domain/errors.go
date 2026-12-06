package domain

import "errors"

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
