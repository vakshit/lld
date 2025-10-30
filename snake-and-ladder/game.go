package snakeandladder

import (
	"errors"
	"fmt"

	"github.com/vakshit/lld/utils"
)

type IGame interface {
	AddPlayer(player *Player) *Game
	Start() (*Player, error)
}

type Game struct {
	players []*Player
	board   *Board
	dice    IDice
	ladders []*Ladder
	snakes  []*Snake
}

func NewGame(snakeCount, ladderCount int, board *Board, dice IDice) IGame {
	snakes := make([]*Snake, snakeCount)
	ladders := make([]*Ladder, ladderCount)
	entryPoints := make(map[int]struct{})

	fmt.Printf("Board size: %d -> %d \n", board.start, board.end)
	fmt.Printf("Adding %d snakes \n ", snakeCount)
	i := 0
	for i < snakeCount {
		head := utils.IntBetween(board.start+1, board.end-1)
		_, ok := entryPoints[head]
		if ok {
			continue
		}
		entryPoints[head] = struct{}{}
		tail := utils.IntBetween(board.start, head-1)
		fmt.Printf("Adding snake from %d -> %d \n", head, tail)
		snakes[i] = NewSnake(head, tail)
		i++
	}
	i = 0
	fmt.Printf("Adding %d ladders \n", ladderCount)
	for i < ladderCount {
		start := utils.IntBetween(board.start+1, board.end-1)
		_, ok := entryPoints[start]
		if ok {
			continue
		}
		entryPoints[start] = struct{}{}
		end := utils.IntBetween(start+1, board.end-1)
		fmt.Printf("Adding ladder from %d -> %d \n", start, end)
		ladders[i] = NewLadder(start, end)
		i++
	}
	return &Game{
		board:   board,
		dice:    dice,
		ladders: ladders,
		snakes:  snakes,
	}
}

func (g *Game) AddPlayer(player *Player) *Game {
	g.players = append(g.players, player)
	return g
}

func (g *Game) validateGame() error {
	if len(g.players) < 2 {
		return errors.New("Less than 2 players. cannot play")
	}

	if g.board == nil {
		return errors.New("Board not initalised. Need a board to play on")
	}

	if g.dice == nil {
		return errors.New("Dice not initalised. Need a dice to play with")
	}

	if len(g.snakes) < 1 {
		return errors.New("Atleast one snake should be on the board")
	}

	if len(g.ladders) < 1 {
		return errors.New("Atleast one ladder should be on the board")
	}
	return nil
}

func (g *Game) getPosition(position int) int {
	for i := range g.snakes {
		if position == g.snakes[i].head {
			return g.snakes[i].tail
		}
	}
	for i := range g.ladders {
		if position == g.ladders[i].start {
			return g.ladders[i].end
		}
	}
	return position
}

func (g *Game) Start() (*Player, error) {
	err := g.validateGame()
	if err != nil {
		return nil, err
	}
	pos := 0
	roll := 0
	for true {
		for i := range g.players {
			roll = g.dice.Roll()
			pos = g.getPosition(g.players[i].position + roll)
			if pos == g.board.end {
				fmt.Printf("🎉 Player %s with color %s from %d -> %d with number: %d Wins!!! \n", g.players[i].name, g.players[i].colour, g.players[i].position, pos, roll)
				return g.players[i], nil
			} else if pos < g.board.end {
				fmt.Printf("✅ Moving Player %s with color %s from %d -> %d with number: %d \n", g.players[i].name, g.players[i].colour, g.players[i].position, pos, roll)
				g.players[i].position = pos
			} else {
				fmt.Printf("❌ Not Moving Player %s with color %s from %d -> %d with number: %d \n", g.players[i].name, g.players[i].colour, g.players[i].position, pos, roll)
			}
		}
	}
	return nil, nil
}
