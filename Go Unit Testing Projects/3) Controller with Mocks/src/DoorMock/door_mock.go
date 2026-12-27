package DoorMock

type Door struct {
	IsOpen bool
}

func Open(d *Door) {
	d.IsOpen = true
}

func Close(d *Door) {
	d.IsOpen = false
}
