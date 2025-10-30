package service

import (
	"fmt"
	"sync"

	"github.com/vakshit/lld/cab-booking/domain"
	repo "github.com/vakshit/lld/cab-booking/repository"
	"github.com/vakshit/lld/utils"
)

type IBookingService interface {
	Init(users []*domain.User, cabs []*domain.Cab)
	RequestTrip(trip *domain.Trip) error
	AcceptTrip(tripId string, cabId string) error
}

type BookingService struct {
	userRepo   repo.IUserRepo
	cabRepo    repo.ICabRepo
	tripRepo   repo.ITripRepo
	driverRepo repo.IDriverRepo
	tripLocks  sync.Map // map[string]*sync.Mutex
}

func NewBookingService(
	userRepo repo.IUserRepo,
	cabRepo repo.ICabRepo,
	tripRepo repo.ITripRepo,
	driverRepo repo.IDriverRepo,
) IBookingService {
	return &BookingService{
		userRepo:   userRepo,
		cabRepo:    cabRepo,
		tripRepo:   tripRepo,
		driverRepo: driverRepo,
	}
}

func (svc *BookingService) Init(users []*domain.User, cabs []*domain.Cab) {
	for i := range users {
		svc.userRepo.CreateUser(users[i])
	}
	for i := range cabs {
		svc.cabRepo.CreateCab(cabs[i])
		svc.driverRepo.CreateDriver(cabs[i].Driver())
	}
}

func (svc *BookingService) RequestTrip(trip *domain.Trip) error {
	err := svc.tripRepo.CreateTrip(trip)
	if err != nil {
		return err
	}
	cabIds := svc.cabRepo.GetApplicableCabIds(trip.Source())
	chosenIdx := utils.IntBetween(0, len(cabIds)-2)
	fmt.Printf("Cab IDs: %+v\n", cabIds)
	fmt.Printf("Chosen Cab Idx: %d\n", chosenIdx)
	var wg sync.WaitGroup
	wg.Go(func() {
		err := svc.AcceptTrip(trip.Id(), cabIds[chosenIdx])
		if err != nil {
			fmt.Printf("Error in accepting trip for id: %s, error: %+v\n", trip.Id(), err)
		}
	})
	wg.Go(func() {
		err := svc.AcceptTrip(trip.Id(), cabIds[chosenIdx+1])
		if err != nil {
			fmt.Printf("Error in accepting trip for id: %s, error: %+v\n", trip.Id(), err)
		}
	})
	wg.Wait()
	return nil
}

func (svc *BookingService) AcceptTrip(tripId string, cabId string) error {
	fmt.Printf("Accepting tripId: %s, cabId: %s\n", tripId, cabId)
	val, _ := svc.tripLocks.LoadOrStore(tripId, &sync.Mutex{})
	lock := val.(*sync.Mutex)
	locked := lock.TryLock()
	if !locked {
		return fmt.Errorf("Error in accepting trip by Id for id: %s, accepting already in progress\n", tripId)
	}
	defer lock.Unlock()

	trip, err := svc.tripRepo.GetTripById(tripId)
	if err != nil {
		return err
	}

	err = trip.Accept(cabId)
	if err != nil {
		return err
	}

	return svc.tripRepo.UpdateTrip(&trip)
}
