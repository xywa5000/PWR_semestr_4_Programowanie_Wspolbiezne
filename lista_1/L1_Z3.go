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
	NrOfTravelers = 3
	MinSteps      = 5
	MaxSteps      = 10
	MinDelay      = 10 * time.Millisecond
	MaxDelay      = 50 * time.Millisecond
	BoardWidth    = 3
	BoardHeight   = 3
)

var startTime time.Time
var wg sync.WaitGroup
var tracesChannel = make(chan []Trace, NrOfTravelers)
var occupied = make(map[Position]int) // Mapa zajętych pól
var mutex sync.Mutex // Mutex do synchronizacji dostępu do mapy

func move(position *Position, dx, dy int) {
	position.X = (position.X + dx + BoardWidth) % BoardWidth
	position.Y = (position.Y + dy + BoardHeight) % BoardHeight
}

func isPositionOccupied(position Position) bool {
	mutex.Lock()
	defer mutex.Unlock()
	_, exists := occupied[position]
	return exists
}

func setPositionOccupied(position Position, travelerID int) {
	mutex.Lock()
	defer mutex.Unlock()
	occupied[position] = travelerID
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

	// Zajmujemy początkową pozycję
	setPositionOccupied(traveler.Position, traveler.ID)

	traces := []Trace{{
		Timestamp: time.Since(startTime),
		ID:        traveler.ID,
		Position:  traveler.Position,
		Symbol:    traveler.Symbol,
	}}

	time.Sleep(time.Millisecond * 50) // Czekanie na synchronizację

	for i := 0; i < traveler.Steps; i++ {
		time.Sleep(MinDelay + time.Duration(rand.Intn(int(MaxDelay-MinDelay))))

		var newPosition Position
		switch rand.Intn(4) {
		case 0:
			newPosition = Position{X: traveler.Position.X, Y: traveler.Position.Y - 1} // Up
		case 1:
			newPosition = Position{X: traveler.Position.X, Y: traveler.Position.Y + 1} // Down
		case 2:
			newPosition = Position{X: traveler.Position.X - 1, Y: traveler.Position.Y} // Left
		case 3:
			newPosition = Position{X: traveler.Position.X + 1, Y: traveler.Position.Y} // Right
		}

		// Zapewniamy, że nowa pozycja nie wychodzi poza granice planszy
		move(&newPosition, 0, 0)
		
		// Sprawdzanie, czy nowe pole jest zajęte
		if !isPositionOccupied(newPosition) {
			// Zaktualizowanie pozycji, jeśli nie jest zajęta
			occupied[traveler.Position] = 0 // Zwolnienie poprzedniego pola
			traveler.Position = newPosition
			setPositionOccupied(traveler.Position, traveler.ID)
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
