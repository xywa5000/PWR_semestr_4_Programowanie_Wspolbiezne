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
var occupied = make(map[Position]bool)
var mutex sync.Mutex

func move(position *Position, dx, dy int) {
        position.X = (position.X + dx + BoardWidth) % BoardWidth
        position.Y = (position.Y + dy + BoardHeight) % BoardHeight
}

func isPositionOccupied(position Position) bool {
        mutex.Lock()
        defer mutex.Unlock()
        return occupied[position]
}

func setPositionOccupied(position Position, occupiedState bool) {
        mutex.Lock()
        defer mutex.Unlock()
        occupied[position] = occupiedState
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
        mutex.Lock()
        defer mutex.Unlock()

        if !occupied[newPosition] {
                occupied[traveler.Position] = false
                traveler.Position = newPosition
                occupied[traveler.Position] = true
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