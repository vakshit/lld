package repo

import (
	"fmt"
	"sync"

	"github.com/vakshit/lld/cab-booking/domain"
)

const MaxAcceptableDistance = 3

type ICabRepo interface {
	CreateCab(cab *domain.Cab) error
	GetCabById(cabId string) (domain.Cab, error)
	GetApplicableCabIds(source *domain.Location) []string
}

type CabRepo struct {
	lock *sync.RWMutex
	db   map[string]domain.Cab // map of cabId to Cab
}

func NewCabRepo() ICabRepo {
	return &CabRepo{&sync.RWMutex{}, make(map[string]domain.Cab, 0)}
}

func (repo *CabRepo) CreateCab(cab *domain.Cab) error {
	repo.lock.Lock()
	defer repo.lock.Unlock()
	_, ok := repo.db[cab.Id()]
	if ok {
		return fmt.Errorf("Cab with id: %s already exists\n", cab.Id())
	}
	repo.db[cab.Id()] = *cab
	return nil
}

func (repo *CabRepo) GetCabById(cabId string) (domain.Cab, error) {
	repo.lock.RLock()
	defer repo.lock.RUnlock()
	cab, ok := repo.db[cabId]
	if ok {
		return cab, nil
	}
	return domain.Cab{}, fmt.Errorf("Cab with id %s not found\n", cabId)
}

func (repo *CabRepo) GetApplicableCabIds(source *domain.Location) []string {
	repo.lock.RLock()
	defer repo.lock.RUnlock()
	var applicableCabIds []string
	for _, cab := range repo.db {
		if cab.Driver().Available() && domain.Distance(source, cab.Location()) <= MaxAcceptableDistance {
			applicableCabIds = append(applicableCabIds, cab.Id())
		}
	}
	return applicableCabIds
}
