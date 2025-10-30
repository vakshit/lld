package snakeandladder

import "github.com/vakshit/lld/utils"

type IDice interface {
	Roll() int
}

type Dice struct {
	mn int
	mx int
}

func (d *Dice) Roll() int {
	result := 0
	i := 0
	for i = range 3 {
		roll := utils.IntBetween(d.mn, d.mx)
		result += roll
		if roll != d.mx {
			return result
		}
	}
	if i == 3 || result == 3*d.mx {
		return 0
	}
	return result
}

func NewDice(min, max int) IDice {
	return &Dice{min, max}
}
