package gorolegen

import "strings"

type ErrorDetails struct {
	FilePath string
	Pointer  string
}

type RolegenError struct {
	Message string
	Details ErrorDetails
}

func (err *RolegenError) Error() string {
	segments := make([]string, 0, 2)

	if err.Details.FilePath != "" {
		segments = append(segments, err.Details.FilePath)
	}

	if err.Details.Pointer != "" {
		segments = append(segments, err.Details.Pointer)
	}

	if len(segments) == 0 {
		return err.Message
	}

	return strings.Join(segments, ": ") + ": " + err.Message
}

func newError(message string, details ErrorDetails) error {
	return &RolegenError{
		Message: message,
		Details: details,
	}
}
