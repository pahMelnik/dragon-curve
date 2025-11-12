package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Segment struct {
	A      rl.Vector2
	B      rl.Vector2
	Origin rl.Vector2
}

func (s Segment) Duplicate(origin rl.Vector2) Segment {
	return Segment{
		A:      s.A,
		B:      s.B,
		Origin: origin,
	}
}

func (s *Segment) Rotate() {
	va := rl.Vector2Subtract(s.A, s.Origin)
	vb := rl.Vector2Subtract(s.B, s.Origin)

	va = rl.Vector2Rotate(va, -rl.Pi/2)
	vb = rl.Vector2Rotate(vb, -rl.Pi/2)

	newA := rl.Vector2Add(s.Origin, va)
	newB := rl.Vector2Add(s.Origin, vb)

	// fmt.Printf("[DEBUG]:\t a old: %v a new %v\n", s.A, newA)
	// fmt.Printf("[DEBUG]:\t b old: %v b new %v\n", s.B, newB)

	s.A = newA
	s.B = newB

	// fmt.Printf("[DEBUG]: segment after rotate: %v\n", s)
}

func (s Segment) Draw() {
	rl.DrawLine(int32(s.A.X), int32(s.A.Y), int32(s.B.X), int32(s.B.Y), rl.White)
}

func (s *Segment) Move(v rl.Vector2) {
	s.A.X += v.X
	s.B.X += v.X
	s.Origin.X += v.X

	s.A.Y += v.Y
	s.B.Y += v.Y
	s.Origin.Y += v.Y
}

func (s *Segment) Scale(origin rl.Vector2, scale float32) {
	distA := rl.Vector2Distance(s.A, origin)
	s.A = rl.Vector2MoveTowards(s.A, origin, distA*(scale-1))

	distB := rl.Vector2Distance(s.B, origin)
	s.B = rl.Vector2MoveTowards(s.B, origin, distB*(scale-1))

	distOrigin := rl.Vector2Distance(s.Origin, origin)
	s.Origin = rl.Vector2MoveTowards(s.Origin, origin, distOrigin*scale)
}

func main() {
	var endSegment Segment
	segments := make([]Segment, 0)
	firstTime := true

	rl.InitWindow(1280, 720, "dragon curve")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	scale := float32(1)
	zeroPoint := rl.NewVector2(0, 0)

	a := rl.NewVector2(300, 300)
	b := rl.NewVector2(300, 310)
	endSegment = Segment{a, b, b}
	segments = append(segments, endSegment)
	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.DarkGray)

		for _, segment := range segments {
			segment.Move(zeroPoint)
			segment.Scale(zeroPoint, scale)
			segment.Draw()
		}

		rl.DrawText(
			fmt.Sprintf("Segments count: %d", len(segments)), 0, 0, 20, rl.Red)

		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			newSegments := make([]Segment, 0, len(segments))
			for _, segment := range segments {
				newS := segment.Duplicate(endSegment.A)
				if firstTime {
					newS.Origin = endSegment.B
					firstTime = false
				}
				newS.Rotate()
				newSegments = append(newSegments, newS)
			}
			endSegment = newSegments[0]
			segments = append(segments, newSegments...)
		}

		switch rl.GetKeyPressed() {
		// INFO: Move curve
		case rl.KeyW:
			zeroPoint.Y -= 50
		case rl.KeyS:
			zeroPoint.Y += 50
		case rl.KeyA:
			zeroPoint.X -= 50
		case rl.KeyD:
			zeroPoint.X += 50
		// INFO: Change scale
		case rl.KeyN:
			scale -= scale * 0.1
		case rl.KeyM:
			scale += scale * 0.1
		}

		rl.EndDrawing()
	}
}
