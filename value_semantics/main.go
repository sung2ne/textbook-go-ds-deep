package main

import "fmt"

type Point struct {
	X, Y int
}

func move(p Point, dx, dy int) Point {
	p.X += dx // p는 복사본이므로 원본에 영향 없음
	p.Y += dy
	return p
}

func moveMut(p *Point, dx, dy int) {
	p.X += dx // 원본을 직접 수정
	p.Y += dy
}

func main() {
	p := Point{1, 2}

	p2 := move(p, 3, 4)
	fmt.Println(p)  // {1 2} — 변하지 않음
	fmt.Println(p2) // {4 6}

	moveMut(&p, 3, 4)
	fmt.Println(p) // {4 6} — 변함
}