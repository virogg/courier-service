package valueobjects

type DeliveryStatus string

const (
	DeliveryStatusAssigned   DeliveryStatus = "assigned"
	DeliveryStatusUnassigned DeliveryStatus = "unassigned"
)

func (s DeliveryStatus) IsValid() bool {
	switch s {
	case DeliveryStatusAssigned, DeliveryStatusUnassigned:
		return true
	default:
		return false
	}
}

func (s DeliveryStatus) String() string {
	return string(s)
}
