package DoorMock

type Door struct {
	IsOpened bool
}

func Open(d *Door) {
	d.IsOpened = true
}

func Close(d *Door) {
	d.IsOpened = false
}
