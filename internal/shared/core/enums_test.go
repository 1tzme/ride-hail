package core

import (
	"encoding/json"
	"fmt"
	"testing"
)

/*
====================
Test structs
====================
*/

type Ride struct {
	Status RideStatus `json:"status"`
}

type RideEvent struct {
	Type RideEventType `json:"type"`
}

type Driver struct {
	Status DriverStatus `json:"status"`
}

type User struct {
	Status UserStatus `json:"status"`
	Role   UserRole   `json:"role"`
}

/*
====================
RideStatus tests
====================
*/

func TestRideStatus_MarshalUnmarshal(t *testing.T) {
	r := Ride{Status: RideStatusInProgress}

	b, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	expected := `{"status":"IN_PROGRESS"}`
	if string(b) != expected {
		t.Fatalf("expected %s, got %s", expected, string(b))
	}

	var decoded Ride
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Status != RideStatusInProgress {
		t.Fatalf("expected %v, got %v", RideStatusInProgress, decoded.Status)
	}
}

/*
====================
RideEventType tests
====================
*/

func TestRideEventType_MarshalUnmarshal(t *testing.T) {
	e := RideEvent{Type: RideEventCompleted}

	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	expected := `{"type":"RIDE_COMPLETED"}`
	if string(b) != expected {
		t.Fatalf("expected %s, got %s", expected, string(b))
	}

	var decoded RideEvent
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Type != RideEventCompleted {
		t.Fatalf("expected %v, got %v", RideEventCompleted, decoded.Type)
	}
}

/*
====================
DriverStatus tests
====================
*/

func TestDriverStatus_MarshalUnmarshal(t *testing.T) {
	d := Driver{Status: DriverStatusAvailable}

	b, err := json.Marshal(d)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	expected := `{"status":"AVAILABLE"}`
	if string(b) != expected {
		t.Fatalf("expected %s, got %s", expected, string(b))
	}

	var decoded Driver
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Status != DriverStatusAvailable {
		t.Fatalf("expected %v, got %v", DriverStatusAvailable, decoded.Status)
	}
}

/*
====================
UserStatus + UserRole tests
====================
*/

func TestUserStatusAndRole_MarshalUnmarshal(t *testing.T) {
	u := User{
		Status: UserStatusActive,
		Role:   UserRoleDriver,
	}

	b, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	expected := `{"status":"ACTIVE","role":"DRIVER"}`
	if string(b) != expected {
		t.Fatalf("expected %s, got %s", expected, string(b))
	}

	var decoded User
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Status != UserStatusActive {
		t.Fatalf("expected %v, got %v", UserStatusActive, decoded.Status)
	}

	if decoded.Role != UserRoleDriver {
		t.Fatalf("expected %v, got %v", UserRoleDriver, decoded.Role)
	}
}

/*
====================
Invalid values tests
====================
*/

func TestInvalidEnum_Unmarshal(t *testing.T) {
	var r Ride
	err := json.Unmarshal([]byte(`{"status":"UNKNOWN"}`), &r)
	if err == nil {
		t.Fatal("expected error for invalid RideStatus")
	}

	var e RideEvent
	err = json.Unmarshal([]byte(`{"type":"BAD_EVENT"}`), &e)
	if err == nil {
		t.Fatal("expected error for invalid RideEventType")
	}

	var d Driver
	err = json.Unmarshal([]byte(`{"status":"FLYING"}`), &d)
	if err == nil {
		t.Fatal("expected error for invalid DriverStatus")
	}
}

func TestQWE(t *testing.T) {
	type qwe struct {
		T VehicleType `json:"ride_type"`
	}
	var q []byte = []byte(`{"ride_type":"ECONOMY"}`)
	var decoded qwe
	if err := json.Unmarshal(q, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.T!= VehicleTypeEconomy {
		t.Fatalf("expected %v, got %v", VehicleTypeEconomy, decoded.T)
	}
	var decoded2 qwe
	var w []byte = []byte(`{"ride_type":"LUXUdsjfkljRY"}`)
	if err := json.Unmarshal(w, &decoded2); err == nil {
		fmt.Println("qweerqwer")
		fmt.Println(err)
		t.Fatalf("expected unmarshal error for invalid VehicleType")
	}
	fmt.Println(decoded2.T.String())
}
