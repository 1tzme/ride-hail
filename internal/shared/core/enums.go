package core

import (
	"encoding/json"
	"fmt"
)

/*
====================
RideStatus
====================
*/

type RideStatus int8

const (
	RideStatusRequested RideStatus = iota
	RideStatusMatched
	RideStatusEnRoute
	RideStatusArrived
	RideStatusInProgress
	RideStatusCompleted
	RideStatusCancelled
)

var rideStatusStrings = []string{
	"REQUESTED",
	"MATCHED",
	"EN_ROUTE",
	"ARRIVED",
	"IN_PROGRESS",
	"COMPLETED",
	"CANCELLED",
}

func (rs RideStatus) String() string {
	if rs < 0 || int(rs) >= len(rideStatusStrings) {
		return "UNKNOWN"
	}
	return rideStatusStrings[rs]
}

func (rs RideStatus) MarshalJSON() ([]byte, error) {
	if rs < 0 || int(rs) >= len(rideStatusStrings) {
		return nil, fmt.Errorf("invalid RideStatus: %d", rs)
	}
	return json.Marshal(rs.String())
}

func (rs *RideStatus) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*rs = RideStatusRequested
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	for i, v := range rideStatusStrings {
		if v == s {
			*rs = RideStatus(i)
			return nil
		}
	}
	return fmt.Errorf("invalid RideStatus: %s", s)
}

/*
====================
RideEventType
====================
*/

type RideEventType int8

const (
	RideEventRequested RideEventType = iota
	RideEventMatched
	RideEventArrived
	RideEventStarted
	RideEventCompleted
	RideEventCancelled
	RideEventStatusChanged
	RideEventLocationUpdated
	RideEventFareAdjusted
)

var rideEventTypeStrings = []string{
	"RIDE_REQUESTED",
	"RIDE_MATCHED",
	"RIDE_ARRIVED",
	"RIDE_STARTED",
	"RIDE_COMPLETED",
	"RIDE_CANCELLED",
	"STATUS_CHANGED",
	"LOCATION_UPDATED",
	"FARE_ADJUSTED",
}

func (ret RideEventType) String() string {
	if ret < 0 || int(ret) >= len(rideEventTypeStrings) {
		return "UNKNOWN"
	}
	return rideEventTypeStrings[ret]
}

func (ret RideEventType) MarshalJSON() ([]byte, error) {
	if ret < 0 || int(ret) >= len(rideEventTypeStrings) {
		return nil, fmt.Errorf("invalid RideEventType: %d", ret)
	}
	return json.Marshal(ret.String())
}

func (ret *RideEventType) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*ret = RideEventRequested
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	for i, v := range rideEventTypeStrings {
		if v == s {
			*ret = RideEventType(i)
			return nil
		}
	}
	return fmt.Errorf("invalid RideEventType: %s", s)
}

/*
====================
DriverStatus
====================
*/

type DriverStatus int8

const (
	DriverStatusOffline DriverStatus = iota
	DriverStatusAvailable
	DriverStatusBusy
	DriverStatusEnRoute
)

var driverStatusStrings = []string{
	"OFFLINE",
	"AVAILABLE",
	"BUSY",
	"EN_ROUTE",
}

func (ds DriverStatus) String() string {
	if ds < 0 || int(ds) >= len(driverStatusStrings) {
		return "UNKNOWN"
	}
	return driverStatusStrings[ds]
}

func (ds DriverStatus) MarshalJSON() ([]byte, error) {
	if ds < 0 || int(ds) >= len(driverStatusStrings) {
		return nil, fmt.Errorf("invalid DriverStatus: %d", ds)
	}
	return json.Marshal(ds.String())
}

func (ds *DriverStatus) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*ds = DriverStatusOffline
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	for i, v := range driverStatusStrings {
		if v == s {
			*ds = DriverStatus(i)
			return nil
		}
	}
	return fmt.Errorf("invalid DriverStatus: %s", s)
}

/*
====================
UserStatus
====================
*/

type UserStatus int8

const (
	UserStatusInactive UserStatus = iota
	UserStatusActive
	UserStatusBanned
)

var userStatusStrings = []string{
	"INACTIVE",
	"ACTIVE",
	"BANNED",
}

func (us UserStatus) String() string {
	if us < 0 || int(us) >= len(userStatusStrings) {
		return "UNKNOWN"
	}
	return userStatusStrings[us]
}

func (us UserStatus) MarshalJSON() ([]byte, error) {
	if us < 0 || int(us) >= len(userStatusStrings) {
		return nil, fmt.Errorf("invalid UserStatus: %d", us)
	}
	return json.Marshal(us.String())
}

func (us *UserStatus) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*us = UserStatusInactive
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	for i, v := range userStatusStrings {
		if v == s {
			*us = UserStatus(i)
			return nil
		}
	}
	return fmt.Errorf("invalid UserStatus: %s", s)
}

/*
====================
UserRole
====================
*/

type UserRole int8

const (
	UserRolePassenger UserRole = iota
	UserRoleDriver
	UserRoleAdmin
)

var userRoleStrings = []string{
	"PASSENGER",
	"DRIVER",
	"ADMIN",
}

func (ur UserRole) String() string {
	if ur < 0 || int(ur) >= len(userRoleStrings) {
		return "UNKNOWN"
	}
	return userRoleStrings[ur]
}

func (ur UserRole) MarshalJSON() ([]byte, error) {
	if ur < 0 || int(ur) >= len(userRoleStrings) {
		return nil, fmt.Errorf("invalid UserRole: %d", ur)
	}
	return json.Marshal(ur.String())
}

func (ur *UserRole) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*ur = UserRolePassenger
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	for i, v := range userRoleStrings {
		if v == s {
			*ur = UserRole(i)
			return nil
		}
	}
	return fmt.Errorf("invalid UserRole: %s", s)
}

type VehicleType int8

const (
	VehicleTypeEconomy VehicleType = iota
	VehicleTypePremium
	VehicleTypeXL
)

var vehicleTypeStrings = []string{
	"ECONOMY",
	"PREMIUM",
	"XL",
}

func (vt VehicleType) String() string {
	if vt < 0 || int(vt) >= len(vehicleTypeStrings) {
		return "UNKNOWN"
	}
	return vehicleTypeStrings[vt]
}

func GetFromStringVehicleType(s string) (VehicleType, error) {
	for i, v := range vehicleTypeStrings {
		if v == s {
			return VehicleType(i), nil
		}
	}
	return VehicleType(-1), fmt.Errorf("invalid VehicleType: %s", s)
}

func (vt VehicleType) MarshalJSON() ([]byte, error) {
	if vt < 0 || int(vt) >= len(vehicleTypeStrings) {
		return nil, fmt.Errorf("invalid VehicleType: %d", vt)
	}
	return json.Marshal(vt.String())
}

func (vt *VehicleType) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return fmt.Errorf("invalid VehicleType")
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	for i, v := range vehicleTypeStrings {
		if v == s {
			*vt = VehicleType(i)
			return nil
		}
	}
	return fmt.Errorf("invalid VehicleType: %s", s)
}
