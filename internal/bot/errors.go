package bot

import "errors"

var (
	ErrFileTooLarge = errors.New("audio file exceeds size limit")
)
