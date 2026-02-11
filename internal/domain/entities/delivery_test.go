package entities

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"service-courier/internal/domain/errors"
	vo "service-courier/internal/domain/valueobjects"
)

func TestDelivery_Validate_Success(t *testing.T) {
	now := time.Now().UTC()
	delivery := NewDelivery(
		1,
		"ORDER-123",
		now,
		now.Add(30*time.Minute),
	)

	err := delivery.Validate()
	assert.NoError(t, err)
}

func TestDelivery_Validate_Error_InvalidCourierID(t *testing.T) {
	now := time.Now().UTC()
	delivery := NewDelivery(
		0,
		"ORDER-123",
		now,
		now.Add(30*time.Minute),
	)

	err := delivery.Validate()
	assert.ErrorIs(t, err, errors.ErrInvalidCourierID)
}

func TestDelivery_Validate_Error_EmptyOrderID(t *testing.T) {
	now := time.Now().UTC()
	delivery := NewDelivery(
		1,
		"",
		now,
		now.Add(30*time.Minute),
	)

	err := delivery.Validate()
	assert.ErrorIs(t, err, errors.ErrOrderIDMissing)
}

func TestDelivery_Validate_Error_DeadlineBeforeAssignedAt(t *testing.T) {
	now := time.Now().UTC()
	delivery := NewDelivery(
		1,
		"ORDER-123",
		now,
		now.Add(-30*time.Minute),
	)

	err := delivery.Validate()
	assert.ErrorIs(t, err, errors.ErrInvalidOrderID)
}

func TestNewDelivery_SetsCorrectStatus(t *testing.T) {
	now := time.Now().UTC()
	delivery := NewDelivery(
		1,
		"ORDER-123",
		now,
		now.Add(30*time.Minute),
	)

	assert.Equal(t, vo.DeliveryStatusAssigned, delivery.Status)
}
