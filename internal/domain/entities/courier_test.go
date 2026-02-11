package entities

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"service-courier/internal/domain/errors"
	vo "service-courier/internal/domain/valueobjects"
)

func TestCourier_ValidateAll_Success(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"+79991234567",
		vo.CourierStatusAvailable,
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateAll()
	assert.NoError(t, err)
}

func TestCourier_ValidateAll_Error_EmptyName(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"",
		"+79991234567",
		vo.CourierStatusAvailable,
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateAll()
	assert.ErrorIs(t, err, errors.ErrNameMissing)
}

func TestCourier_ValidateAll_Error_EmptyPhone(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"",
		vo.CourierStatusAvailable,
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateAll()
	assert.ErrorIs(t, err, errors.ErrPhoneMissing)
}

func TestCourier_ValidateAll_Error_InvalidPhone(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"invalid",
		vo.CourierStatusAvailable,
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateAll()
	assert.ErrorIs(t, err, errors.ErrInvalidPhone)
}

func TestCourier_ValidateAll_Error_InvalidStatus(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"+79991234567",
		vo.CourierStatus("invalid"),
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateAll()
	assert.ErrorIs(t, err, errors.ErrInvalidStatus)
}

func TestCourier_ValidateAll_Error_InvalidTransportType(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"+79991234567",
		vo.CourierStatusAvailable,
		vo.TransportType("invalid"),
		&now,
	)

	err := courier.ValidateAll()
	assert.ErrorIs(t, err, errors.ErrInvalidTransportType)
}

func TestCourier_ValidateIfNotEmpty_Success(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"+79991234567",
		vo.CourierStatusAvailable,
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateIfNotEmpty()
	assert.NoError(t, err)
}

func TestCourier_ValidateIfNotEmpty_Success_EmptyPhone(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"",
		vo.CourierStatusAvailable,
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateIfNotEmpty()
	assert.NoError(t, err)
}

func TestCourier_ValidateIfNotEmpty_Error_InvalidPhone(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"invalid",
		vo.CourierStatusAvailable,
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateIfNotEmpty()
	assert.ErrorIs(t, err, errors.ErrInvalidPhone)
}

func TestCourier_ValidateIfNotEmpty_Error_InvalidStatus(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"+79991234567",
		vo.CourierStatus("invalid"),
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateIfNotEmpty()
	assert.ErrorIs(t, err, errors.ErrInvalidStatus)
}

func TestCourier_ValidateIfNotEmpty_Success_EmptyStatus(t *testing.T) {
	now := time.Now().UTC()
	courier := NewCourier(
		"John Doe",
		"+79991234567",
		vo.CourierStatus(""),
		vo.TransportOnFoot,
		&now,
	)

	err := courier.ValidateIfNotEmpty()
	assert.NoError(t, err)
}
