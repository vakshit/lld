package main

import (
	"fmt"

	domain "github.com/vakshit/lld/cab-booking/domain"
	repo "github.com/vakshit/lld/cab-booking/repository"
	service "github.com/vakshit/lld/cab-booking/service"
	snakeandladder "github.com/vakshit/lld/snake-and-ladder"
)

func SnakeAndLadder() {
	board := snakeandladder.NewBoard(1, 100)
	dice := snakeandladder.NewDice(1, 6)
	game := snakeandladder.NewGame(5, 4, board, dice)
	game.AddPlayer(snakeandladder.NewPlayer("aandu", "red"))
	game.AddPlayer(snakeandladder.NewPlayer("bhandu", "blue"))
	game.AddPlayer(snakeandladder.NewPlayer("pandu", "yellow"))
	game.AddPlayer(snakeandladder.NewPlayer("jhandu", "green"))
	player, err := game.Start()
	if err != nil {
		fmt.Println(err.Error())
	}
	fmt.Printf("Winning Player %+v \n", player)
}

func CabBooking() {
	bookingService := service.NewBookingService(repo.NewUserRepo(), repo.NewCabRepo(), repo.NewTripRepo(), repo.NewDriverRepo())
	users := []*domain.User{
		domain.NewUser("User1", "12345", "user1@example.com"),
		domain.NewUser("User2", "67890", "user2@example.com"),
		domain.NewUser("User3", "54321", "user3@example.com"),
		domain.NewUser("User4", "98765", "user4@example.com"),
	}
	cabs := []*domain.Cab{
		domain.NewCab("Cab1", domain.NewLocation(1, 2), domain.NewDriver("Driver1", "12345", 25)),
		domain.NewCab("Cab2", domain.NewLocation(2, 1), domain.NewDriver("Driver2", "67890", 30)),
		domain.NewCab("Cab3", domain.NewLocation(5, 6), domain.NewDriver("Driver3", "54321", 35)),
		domain.NewCab("Cab4", domain.NewLocation(7, 8), domain.NewDriver("Driver4", "98765", 40)),
	}
	bookingService.Init(users, cabs)
	bookingService.RequestTrip(domain.NewTrip(users[0].Id(), domain.NewLocation(0, 0), domain.NewLocation(10, 20)))
}

func main() {
	SnakeAndLadder()
	CabBooking()
}
