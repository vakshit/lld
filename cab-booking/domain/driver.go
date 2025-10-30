package domain

import "github.com/google/uuid"

type Driver struct {
	id        string
	name      string
	phone     string
	age       int
	rating    float64
	available bool
}

func (d *Driver) Id() string {
	return d.id
}
func (d *Driver) Name() string {
	return d.name
}
func (d *Driver) Phone() string {
	return d.phone
}
func (d *Driver) Age() int {
	return d.age
}
func (d *Driver) Rating() float64 {
	return d.rating
}
func (d *Driver) Available() bool {
	return d.available
}
func (d *Driver) SetAvailable(available bool) {
	d.available = available
}
func NewDriver(name, phone string, age int) *Driver {
	return &Driver{uuid.New().String(), name, phone, age, 0, true}
}
