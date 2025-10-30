package snakeandladder

type Player struct {
	name     string
	colour   string
	position int
}

func NewPlayer(name, colour string) *Player {
	return &Player{name, colour, 0}
}
