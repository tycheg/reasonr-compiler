package model

import (
	"strconv"
	"strings"
)

// File is a file value (plan 0028): the file's identifier in the files
// store, its media type, size and name. At run time it is a string
// id|media|size|name.
type File struct {
	ID    string
	Media string
	Size  int64
	Name  string
}

// FileSigned separates a file's id from the signature of the link it was
// shown with (id~signature): a client passes a shown file back that way,
// and the engine checks the signature and keeps the id (plan 0028).
const FileSigned = "~"

// FileValue is the string of a file value.
func FileValue(id, media string, size int64, name string) string {
	return id + "|" + media + "|" + strconv.FormatInt(size, 10) + "|" + name
}

// ParseFile reads the string of a file value.
func ParseFile(s string) (File, bool) {
	parts := strings.SplitN(s, "|", 4)
	if len(parts) != 4 || parts[0] == "" {
		return File{}, false
	}
	size, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || size < 0 {
		return File{}, false
	}
	return File{ID: parts[0], Media: parts[1], Size: size, Name: parts[3]}, true
}
