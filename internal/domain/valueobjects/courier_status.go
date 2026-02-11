package valueobjects

type CourierStatus string

const (
	CourierStatusAvailable CourierStatus = "available"
	CourierStatusBusy      CourierStatus = "busy"
	CourierStatusPaused    CourierStatus = "paused"
)

func (s CourierStatus) IsValid() bool {
	switch s {
	case CourierStatusAvailable, CourierStatusBusy, CourierStatusPaused:
		return true
	default:
		return false
	}
}

func (s CourierStatus) String() string {
	return string(s)
}
