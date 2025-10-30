package snakeandladder

type Snake struct {
	head int
	tail int
}

func NewSnake(head, tail int) *Snake {
	return &Snake{head, tail}
}
