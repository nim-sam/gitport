package sizable

// Every defined dashboard sub-model must implement the
// sizable interface. This is used for automating the window
// resizing logic.
type Sizable interface {
	Width(int)
	Height(int)
}
