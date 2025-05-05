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
	ID        int
	Symbol    rune
	Position  Position
	Steps     int
	Direction int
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
var occupied = make([][]bool, BoardHeight)
var boardMutexes = make([][]*sync.Mutex, BoardHeight)

func init() {
	for i := 0; i < BoardHeight; i++ {
		occupied[i] = make([]bool, BoardWidth)
		boardMutexes[i] = make([]*sync.Mutex, BoardWidth)
		for j := 0; j < BoardWidth; j++ {
			boardMutexes[i][j] = &sync.Mutex{}
		}
	}
}

func move(position *Position, dx, dy int) {
	position.X = (position.X + dx + BoardWidth) % BoardWidth
	position.Y = (position.Y + dy + BoardHeight) % BoardHeight
}

func getMutexForPosition(pos Position) *sync.Mutex {
	return boardMutexes[pos.Y][pos.X]
}

func isPositionOccupied(position Position) bool {
	mutex := getMutexForPosition(position)
	mutex.Lock()
	defer mutex.Unlock()
	return occupied[position.Y][position.X]
}

func setPositionOccupied(position Position, occupiedState bool) {
	mutex := getMutexForPosition(position)
	mutex.Lock()
	defer mutex.Unlock()
	occupied[position.Y][position.X] = occupiedState
}

func findUnoccupiedPosition() Position {
	for {
		pos := Position{X: rand.Intn(BoardWidth), Y: rand.Intn(BoardHeight)}
		if !isPositionOccupied(pos) {
			setPositionOccupied(pos, true)
			return pos
		}
	}
}

func moveTraveler(traveler *Traveler, newPosition Position) bool {
	currentMutex := getMutexForPosition(traveler.Position)
	newMutex := getMutexForPosition(newPosition)

	if traveler.Position == newPosition {
		currentMutex.Lock()
		defer currentMutex.Unlock()
	} else if traveler.Position.Y < newPosition.Y || (traveler.Position.Y == newPosition.Y && traveler.Position.X < newPosition.X) {
		currentMutex.Lock()
		defer currentMutex.Unlock()
		newMutex.Lock()
		defer newMutex.Unlock()
	} else {
		newMutex.Lock()
		defer newMutex.Unlock()
		currentMutex.Lock()
		defer currentMutex.Unlock()
	}

	if !occupied[newPosition.Y][newPosition.X] {
		occupied[traveler.Position.Y][traveler.Position.X] = false
		traveler.Position = newPosition
		occupied[traveler.Position.Y][traveler.Position.X] = true
		return true
	}
	return false
}

func traveler(id int, seed int64, symbol rune) {
	defer wg.Done()
	rand.Seed(seed)
	position := Position{X: id, Y: id}
	traveler := Traveler{
		ID:        id,
		Symbol:    symbol,
		Position:  position,
		Steps:     MinSteps + rand.Intn(MaxSteps-MinSteps+1),
		Direction: rand.Intn(2),
	}

	traces := []Trace{{
		Timestamp: time.Since(startTime),
		ID:        traveler.ID,
		Position:  traveler.Position,
		Symbol:    traveler.Symbol,
	}}
	time.Sleep(time.Millisecond * 50)

	for i := 0; i < traveler.Steps; i++ {
		time.Sleep(MinDelay + time.Duration(rand.Intn(int(MaxDelay-MinDelay))))

		var newPosition Position
		switch (traveler.ID % 2) * 2 + traveler.Direction {
		case 0:
			newPosition = Position{X: traveler.Position.X, Y: traveler.Position.Y - 1}
		case 1:
			newPosition = Position{X: traveler.Position.X, Y: traveler.Position.Y + 1}
		case 2:
			newPosition = Position{X: traveler.Position.X - 1, Y: traveler.Position.Y}
		case 3:
			newPosition = Position{X: traveler.Position.X + 1, Y: traveler.Position.Y}
		}

		move(&newPosition, 0, 0)

		if moveTraveler(&traveler, newPosition) {
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        traveler.ID,
				Position:  traveler.Position,
				Symbol:    traveler.Symbol,
			})
		} else {
			delay := time.Duration(rand.Intn(int(MaxDelay)))
			time.Sleep(delay)
			if moveTraveler(&traveler, newPosition) {
				traces = append(traces, Trace{
					Timestamp: time.Since(startTime),
					ID:        traveler.ID,
					Position:  traveler.Position,
					Symbol:    traveler.Symbol,
				})
			} else {
				traces = append(traces, Trace{
					Timestamp: time.Since(startTime),
					ID:        traveler.ID,
					Position:  traveler.Position,
					Symbol:    rune(int(traveler.Symbol) + 32),
				})
				break
			}
		}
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
	if BoardHeight*BoardWidth < NrOfTravelers {
		fmt.Println("Niepoprawna liczba podroznikow!")
	} else {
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
}