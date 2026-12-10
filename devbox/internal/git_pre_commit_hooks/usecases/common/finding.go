package common

// Finding identifies a detected value in the original staged file.
type Finding struct {
	Line, Column  int
	Value, Reason string
}
