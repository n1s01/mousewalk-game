package main

import (
	"math/rand"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	getCursorPos     = user32.NewProc("GetCursorPos")
	setCursorPos     = user32.NewProc("SetCursorPos")
	getSystemMetrics = user32.NewProc("GetSystemMetrics")
)

type Point struct {
	X, Y int32
}

type Cursor struct {
	x, y   float64
	vx, vy float64
	width  float64
	height float64
}

func getScreenSize() (int32, int32) {
	width, _, _ := getSystemMetrics.Call(0)
	height, _, _ := getSystemMetrics.Call(1)
	return int32(width), int32(height)
}

func getCursorPosition() Point {
	var pt Point
	getCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt
}

func setCursorPosition(x, y int32) {
	setCursorPos.Call(uintptr(x), uintptr(y))
}

func randomSpeed() float64 {
	return float64(2 + rand.Intn(7))
}

func (c *Cursor) update() {
	c.x += c.vx
	c.y += c.vy

	if c.x <= 0 {
		c.x = 0
		speed := randomSpeed()
		c.vx = speed
		c.vy = speed * (c.vy / abs(c.vy))
	} else if c.x >= c.width-1 {
		c.x = c.width - 1
		speed := randomSpeed()
		c.vx = -speed
		c.vy = speed * (c.vy / abs(c.vy))
	}

	if c.y <= 0 {
		c.y = 0
		speed := randomSpeed()
		c.vy = speed
		c.vx = speed * (c.vx / abs(c.vx))
	} else if c.y >= c.height-1 {
		c.y = c.height - 1
		speed := randomSpeed()
		c.vy = -speed
		c.vx = speed * (c.vx / abs(c.vx))
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func (c *Cursor) isUserMoving(lastPos Point) bool {
	currentPos := getCursorPosition()
	expectedPos := Point{X: int32(c.x), Y: int32(c.y)}

	if currentPos.X != lastPos.X || currentPos.Y != lastPos.Y {
		dx := currentPos.X - expectedPos.X
		dy := currentPos.Y - expectedPos.Y
		return dx*dx+dy*dy > 4
	}
	return false
}

func main() {
	rand.Seed(time.Now().UnixNano())

	width, height := getScreenSize()
	startPos := getCursorPosition()

	speed := randomSpeed()
	direction := []float64{-1, 1}[rand.Intn(2)]

	cursor := &Cursor{
		x:      float64(startPos.X),
		y:      float64(startPos.Y),
		vx:     speed * direction,
		vy:     speed * direction * []float64{-1, 1}[rand.Intn(2)],
		width:  float64(width),
		height: float64(height),
	}

	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		lastPos := Point{X: int32(cursor.x), Y: int32(cursor.y)}

		if cursor.isUserMoving(lastPos) {
			return
		}

		cursor.update()
		setCursorPosition(int32(cursor.x), int32(cursor.y))
	}
}
