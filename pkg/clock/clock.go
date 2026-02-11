package clock

import "time"

type Real struct{}

func NewReal() *Real {
	return &Real{}
}

func (c *Real) Now() time.Time {
	return time.Now().UTC()
}

// Fixed time for testing
type Fixed struct {
	fixedTime time.Time
}

func NewFixed(t time.Time) *Fixed {
	return &Fixed{fixedTime: t}
}

func (c *Fixed) Now() time.Time {
	return c.fixedTime
}

func (c *Fixed) SetTime(t time.Time) {
	c.fixedTime = t
}
