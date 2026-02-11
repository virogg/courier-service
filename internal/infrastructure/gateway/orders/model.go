package orders

import "time"

type Order struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}
