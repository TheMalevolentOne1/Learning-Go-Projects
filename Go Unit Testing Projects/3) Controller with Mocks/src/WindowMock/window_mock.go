package WindowMock

type Window struct {
	isOpened bool
}

func Open(w *Window) {
	w.isOpened = true
}

func Close(w *Window) {
	w.isOpened = false
}
