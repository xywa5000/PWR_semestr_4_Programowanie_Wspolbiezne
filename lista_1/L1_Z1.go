package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Position struct {
	X, Y int
}

type Trace struct {
	Timestamp time.Duration
	ID        int
	Position  Position
	Symbol    rune
}

type Traveler struct {
	ID       int
	Symbol   rune
	Position Position
	Steps    int
}

const (
	NrOfTravelers = 15
	MinSteps      = 10
	MaxSteps      = 100
	MinDelay      = 10 * time.Millisecond
	MaxDelay      = 50 * time.Millisecond
	BoardWidth    = 15
	BoardHeight   = 15
)

var startTime time.Time
var wg sync.WaitGroup
var tracesChannel = make(chan []Trace, NrOfTravelers)

func move(position *Position, dx, dy int) {
	position.X = (position.X + dx + BoardWidth) % BoardWidth
	position.Y = (position.Y + dy + BoardHeight) % BoardHeight
}

func traveler(id int, seed int64, symbol rune) {
	defer wg.Done()
	rand.Seed(seed)
	traveler := Traveler{
		ID:     id,
		Symbol: symbol,
		Position: Position{
			X: rand.Intn(BoardWidth),
			Y: rand.Intn(BoardHeight),
		},
		Steps: MinSteps + rand.Intn(MaxSteps-MinSteps+1),
	}

	traces := []Trace{{
		Timestamp: time.Since(startTime),
		ID:        traveler.ID,
		Position:  traveler.Position,
		Symbol:    traveler.Symbol,
	}}

	time.Sleep(time.Millisecond * 50) // Czekanie na synchronizację

	for i := 0; i < traveler.Steps; i++ {
		time.Sleep(MinDelay + time.Duration(rand.Intn(int(MaxDelay-MinDelay))))
		switch rand.Intn(4) {
		case 0:
			move(&traveler.Position, 0, -1) // Up
		case 1:
			move(&traveler.Position, 0, 1) // Down
		case 2:
			move(&traveler.Position, -1, 0) // Left
		case 3:
			move(&traveler.Position, 1, 0) // Right
		}
		traces = append(traces, Trace{
			Timestamp: time.Since(startTime),
			ID:        traveler.ID,
			Position:  traveler.Position,
			Symbol:    traveler.Symbol,
		})
	}

	tracesChannel <- traces
}

func printer() {
	defer wg.Done()
	for i := 0; i < NrOfTravelers; i++ {
		traces := <-tracesChannel
		for _, trace := range traces {
			fmt.Printf("%.3f %d %d %d %c\n",
				trace.Timestamp.Seconds(), trace.ID, trace.Position.X, trace.Position.Y, trace.Symbol)
		}
	}
}

func main() {
	fmt.Printf("-1 %d %d %d\n", NrOfTravelers, BoardWidth, BoardHeight)
	startTime = time.Now()

	wg.Add(NrOfTravelers + 1)
	go printer()

	symbol := 'A'
	for i := 0; i < NrOfTravelers; i++ {
		go traveler(i, time.Now().UnixNano()+int64(i), symbol)
		symbol++
	}

	wg.Wait()
	close(tracesChannel)
}
