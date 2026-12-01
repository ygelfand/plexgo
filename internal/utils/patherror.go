package utils

import "strings"

type PathError struct {
	Path string
	Err  error
}

func (e *PathError) Error() string { return e.Path + ": " + e.Err.Error() }

func (e *PathError) Unwrap() error { return e.Err }

func at(step string, err error) error {
	if err == nil {
		return nil
	}
	inner, ok := err.(*PathError)
	if !ok {
		return &PathError{Path: step, Err: err}
	}
	if strings.HasPrefix(inner.Path, "[") {
		return &PathError{Path: step + inner.Path, Err: inner.Err}
	}
	return &PathError{Path: step + "." + inner.Path, Err: inner.Err}
}
