package repo

import (
	"fmt"
	"sync"

	"github.com/vakshit/lld/cab-booking/domain"
)

type IDriverRepo interface {
	CreateDriver(driver *domain.Driver) error
	UpdateDriverAvailbility(driverId string, available bool) error
	GetDriverById(driverId string) (domain.Driver, error)
}

type DriverRepo struct {
	lock *sync.RWMutex
	db   map[string]domain.Driver // map of driverId to Driver
}

func NewDriverRepo() IDriverRepo {
	return &DriverRepo{&sync.RWMutex{}, make(map[string]domain.Driver, 0)}
}

func (repo *DriverRepo) CreateDriver(driver *domain.Driver) error {
	repo.lock.Lock()
	defer repo.lock.Unlock()
	_, ok := repo.db[driver.Id()]
	if ok {
		return fmt.Errorf("Driver with id: %s already exists\n", driver.Id())
	}
	repo.db[driver.Id()] = *driver
	return nil
}

func (repo *DriverRepo) UpdateDriverAvailbility(driverId string, available bool) error {
	repo.lock.Lock()
	defer repo.lock.Unlock()
	driver, ok := repo.db[driverId]
	if !ok {
		return fmt.Errorf("Driver with id %s not found\n", driverId)
	}
	driver.SetAvailable(available)
	repo.db[driverId] = driver
	return nil
}

func (repo *DriverRepo) GetDriverById(driverId string) (domain.Driver, error) {
	repo.lock.RLock()
	defer repo.lock.RUnlock()
	driver, ok := repo.db[driverId]
	if ok {
		return driver, nil
	}
	return domain.Driver{}, fmt.Errorf("Driver with id %s not found\n", driverId)
}
