package snakeandladder

type Board struct {
	start int
	end   int
}

func NewBoard(start, end int) *Board {
	return &Board{start, end}
}
