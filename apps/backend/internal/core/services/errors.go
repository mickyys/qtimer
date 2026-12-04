package services

import "errors"

var (
	ErrFileHashMismatch      = errors.New("file hash mismatch")
	ErrInvalidFileExtension  = errors.New("invalid file extension")
	ErrInvalidObjectID       = errors.New("invalid object id")
	ErrInvalidIncremental    = errors.New("invalid incremental upload")
)
