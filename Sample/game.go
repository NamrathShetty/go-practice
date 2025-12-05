package main

import "fmt"

type SpecialPos struct {
	Position
}

func (sp *SpecialPos) MoveSP(x, y float64) {
	sp.x = x * x
	sp.y = y * y
}

type Position struct {
	x float64
	y float64
}

func (p *Position) Move(x, y float64) {
	p.x += x
	p.y += y
}

func (p *Position) Teleport(x, y float64) {
	p.x = x
	p.y = y
}

type Player struct {
	*Position
}

func NewPlayer() *Player {
	return &Player{
		Position: &Position{},
	}
}

type Enemy struct {
	*SpecialPos
}

func NewEnemy() *Enemy {
	return &Enemy{
		SpecialPos: &SpecialPos{},
	}
}

func main() {
	raidBoss := NewEnemy()
	raidBoss.MoveSP(1.1, 10.40)
	fmt.Println(raidBoss.Position)
}
