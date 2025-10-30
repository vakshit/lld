package main

import (
	"fmt"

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

func main() {
	SnakeAndLadder()

}
