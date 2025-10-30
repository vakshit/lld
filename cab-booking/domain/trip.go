package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vakshit/lld/utils"
)

const FareMultiplier = 2

type TripState string

const (
	TripStateRequested = "REQUESTED"
	TripStateAccepted  = "ACCEPTED"
	TripStateCancelled = "CANCELLED"
	TripStateOngoing   = "ONGOING"
	TripStateEnded     = "ENDED"
)

type Trip struct {
	id          string
	cabId       *string
	userId      string
	otp         int
	source      *Location
	destination *Location
	fare        float64
	requestedAt string
	acceptedAt  string
	state       TripState
}

func NewTrip(userId string, source, destination *Location) *Trip {
	return &Trip{
		id:          uuid.New().String(),
		userId:      userId,
		source:      source,
		destination: destination,
		fare:        getFare(source, destination),
		requestedAt: time.Now().String(),
		state:       TripStateRequested,
	}
}

func (t *Trip) Id() string {
	return t.id
}

func (t *Trip) CabId() *string {
	return t.cabId
}
func (t *Trip) UserId() string {
	return t.userId
}
func (t *Trip) Otp() int {
	return t.otp
}
func (t *Trip) Source() *Location {
	return t.source
}
func (t *Trip) Destination() *Location {
	return t.destination
}
func (t *Trip) Fare() float64 {
	return t.fare
}
func (t *Trip) RequestedAt() string {
	return t.requestedAt
}
func (t *Trip) AcceptedAt() string {
	return t.acceptedAt
}
func (t *Trip) State() TripState {
	return t.state
}

func (t *Trip) Accept(cabId string) error {
	if t.state != TripStateRequested {
		return errors.New("Trip not in requested state, cannot accept ride")
	}

	t.otp = utils.IntBetween(1000, 9999)
	t.cabId = &cabId
	t.acceptedAt = time.Now().String()
	t.state = TripStateAccepted
	fmt.Printf("Trip Accepted, details: %+v\n", t)
	return nil
}

func getFare(source, destination *Location) float64 {
	return utils.RoundFloat(Distance(source, destination)*FareMultiplier, utils.FloatRoundPrecisionTwo)
}
