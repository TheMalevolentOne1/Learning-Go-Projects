package WindowMock

type Window struct {
	IsOpen bool
}

func Open(w *Window) {
	w.IsOpen = true
}

func Close(w *Window) {
	w.IsOpen = false
}
