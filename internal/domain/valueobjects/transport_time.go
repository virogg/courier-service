package valueobjects

type TransportType string

const (
	TransportOnFoot  TransportType = "on_foot"
	TransportScooter TransportType = "scooter"
	TransportCar     TransportType = "car"
)

func (t TransportType) IsValid() bool {
	switch t {
	case TransportOnFoot, TransportScooter, TransportCar:
		return true
	default:
		return false
	}
}

func (t TransportType) String() string {
	return string(t)
}
