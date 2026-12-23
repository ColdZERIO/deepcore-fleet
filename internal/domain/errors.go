package domain

import "errors"

var (
	ErrDroneNotFound      = errors.New("drone not found")
	ErrDroneAlreadyExists = errors.New("drone already exists")
	ErrDroneCannotLaunch  = errors.New("drone cannot launch")
	ErrDroneLowBattery    = errors.New("drone battery is too low")
)
