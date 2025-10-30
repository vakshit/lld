package repo

import (
	"fmt"
	"sync"

	"github.com/vakshit/lld/cab-booking/domain"
)

type ITripRepo interface {
	CreateTrip(trip *domain.Trip) error
	UpdateTrip(trip *domain.Trip) error
	GetTripById(tripId string) (domain.Trip, error)
	GetTripsByUserId(userId string) ([]domain.Trip, error)
}

type TripRepo struct {
	lock    *sync.RWMutex
	tripIdx map[string]domain.Trip   // map of tripId to trip
	userIdx map[string][]domain.Trip // map of userId -> trips
}

func NewTripRepo() ITripRepo {
	return &TripRepo{&sync.RWMutex{}, make(map[string]domain.Trip), make(map[string][]domain.Trip)}
}

func (repo *TripRepo) CreateTrip(trip *domain.Trip) error {
	repo.lock.Lock()
	defer repo.lock.Unlock()
	_, ok := repo.tripIdx[trip.Id()]
	if ok {
		return fmt.Errorf("Trip with id: %s already exists\n", trip.Id())
	}
	repo.tripIdx[trip.Id()] = *trip
	repo.userIdx[trip.UserId()] = append(repo.userIdx[trip.UserId()], *trip)
	return nil
}

func (repo *TripRepo) UpdateTrip(trip *domain.Trip) error {
	repo.lock.Lock()
	defer repo.lock.Unlock()
	_, ok := repo.tripIdx[trip.Id()]
	if !ok {
		return fmt.Errorf("Trip with id: %s does not exist, cannot update\n", trip.Id())
	}
	repo.tripIdx[trip.Id()] = *trip
	repo.userIdx[trip.UserId()] = append(repo.userIdx[trip.UserId()], *trip)
	return nil
}

func (repo *TripRepo) GetTripById(tripId string) (domain.Trip, error) {
	repo.lock.RLock()
	defer repo.lock.RUnlock()
	trip, ok := repo.tripIdx[tripId]
	if ok {
		return trip, nil
	}
	return domain.Trip{}, fmt.Errorf("Trip with id %s not found\n", tripId)
}

func (repo *TripRepo) GetTripsByUserId(userId string) ([]domain.Trip, error) {
	repo.lock.RLock()
	defer repo.lock.RUnlock()
	trips, ok := repo.userIdx[userId]
	if ok {
		return trips, nil
	}
	return nil, fmt.Errorf("No trips found for user Id: %s\n", userId)
}
