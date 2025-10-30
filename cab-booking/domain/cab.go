package domain

import (
	"github.com/google/uuid"
)

type Cab struct {
	id            string
	vehicleNumber string
	location      *Location
	driver        *Driver
}

func NewCab(vehicleNumber string, location *Location, driver *Driver) *Cab {
	return &Cab{uuid.New().String(), vehicleNumber, location, driver}
}

func (c *Cab) Id() string {
	return c.id
}

func (c *Cab) VehicleNumber() string {
	return c.vehicleNumber
}

func (c *Cab) Location() *Location {
	return c.location
}

func (c *Cab) Driver() *Driver {
	return c.driver
}

func (c *Cab) SetLocation(l *Location) *Cab {
	c.location = l
	return c
}

func (c *Cab) SetDriver(d *Driver) *Cab {
	c.driver = d
	return c
}
