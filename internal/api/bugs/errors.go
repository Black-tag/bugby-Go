package bugs

import "errors"

var (
	ErrBugNotFound      = errors.New("bug not found")
	ErrNothingToUpdate  = errors.New("nothing to update")
	ErrInvalidReporter  = errors.New("invalid posted_by user")
	ErrInvalidStatus    = errors.New("invalid status")
	ErrInvalidPriority  = errors.New("invalid priority")
)