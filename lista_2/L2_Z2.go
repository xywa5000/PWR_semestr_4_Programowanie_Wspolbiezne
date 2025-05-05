package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Przydział id
// (0; NrOfTravelers - 1) 				-> travelers
// (NrOfTravelers; NrOfWildlings - 1) 	-> wildlings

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

type Wildling struct {
	ID       int
	Symbol   rune
	Position Position
	LifeTime time.Duration
}

// Typ żądania dla goroutine pola
type FieldRequest struct {
	Type     string
	Position Position // Pozycja, której dotyczy żądanie (zazwyczaj własna pozycja pola)
	ClientID int      // ID klienta wysyłającego żądanie (np. ID podróżnika lub sąsiedniego pola)
	Symbol   rune     // Dodatkowe dane, np. symbol podróżnika
	RespCh   chan FieldResponse
	NewPosition Position // Dla żądania zmiany pozycji
}

// Typ odpowiedzi od goroutine pola
type FieldResponse struct {
	Occupied bool
	Success  bool // Czy operacja się powiodła (np. ruch)
}

const (
	// Travelers
	NrOfTravelers = 10
	MinSteps      = 10
	MaxSteps      = 100
	MinDelay      = 10 * time.Millisecond
	MaxDelay      = 50 * time.Millisecond
	// Wildling
	NrOfWildlings    = 10
	MinTime          = 100 * time.Millisecond
	MaxTime          = 500 * time.Millisecond
	SpawnProbability = 0.5
	SpawnInterval    = 100 * time.Millisecond
	// Board
	BoardWidth  = 10
	BoardHeight = 10
)

var startTime time.Time
var wg sync.WaitGroup
var tracesChannel = make(chan []Trace, NrOfTravelers+NrOfWildlings)
var board = make([][]*Field, BoardHeight) // Deklaracja bez inicjalizacji w init()
var nextWildlingSymbol rune = '0'         // Symbol dla następnego dzikiego lokatora

// Struktura reprezentująca pole i jego "wątek"
type Field struct {
	Position Position
	occupied bool
	occupantID int
	requestCh chan FieldRequest
}

// Funkcja obsługująca logikę pojedynczego pola (serwer)
func (f *Field) run() {
	for req := range f.requestCh {
		switch req.Type {
		case "isOccupied":
			req.RespCh <- FieldResponse{Occupied: f.occupied}
		case "tryOccupy":
			if !f.occupied {
				f.occupied = true
				f.occupantID = req.ClientID
				req.RespCh <- FieldResponse{Occupied: false, Success: true}
			} else {
				req.RespCh <- FieldResponse{Occupied: true, Success: false}
			}
		case "tryLeave":
			if f.occupied && f.occupantID == req.ClientID {
				f.occupied = false
				f.occupantID = 0
				req.RespCh <- FieldResponse{Success: true}
			} else {
				req.RespCh <- FieldResponse{Success: false}
			}
		default:
			fmt.Printf("Nieznane żądanie dla pola %v: %v\n", f.Position, req.Type)
		}
	}
}

// Funkcja do wysyłania żądania do goroutine pola (klient)
func sendFieldRequest(field *Field, reqType string, clientID int, newPosition Position) FieldResponse {
	respCh := make(chan FieldResponse)
	field.requestCh <- FieldRequest{
		Type:        reqType,
		Position:    field.Position,
		ClientID:    clientID,
		RespCh:      respCh,
		NewPosition: newPosition,
	}
	return <-respCh
}

func move(position *Position, dx, dy int) {
	position.X = (position.X + dx + BoardWidth) % BoardWidth
	position.Y = (position.Y + dy + BoardHeight) % BoardHeight
}

func findUnoccupiedPosition(clientID int) Position {
	for {
		pos := Position{X: rand.Intn(BoardWidth), Y: rand.Intn(BoardHeight)}
		resp := sendFieldRequest(board[pos.Y][pos.X], "tryOccupy", clientID, Position{})
		if resp.Success {
			return pos
		}
		time.Sleep(10 * time.Millisecond) // Unikaj zapętlenia na pełnej planszy
	}
}

func tryMoveTraveler(traveler *Traveler, newPosition Position) bool {
	// Zapytaj docelowe pole o możliwość zajęcia
	respNew := sendFieldRequest(board[newPosition.Y][newPosition.X], "tryOccupy", traveler.ID, Position{})
	if respNew.Success {
		// Spróbuj opuścić bieżące pole
		respCurrent := sendFieldRequest(board[traveler.Position.Y][traveler.Position.X], "tryLeave", traveler.ID, Position{})
		if respCurrent.Success {
			traveler.Position = newPosition
			return true
		} else {
			// Jeśli nie udało się opuścić bieżącego pola, zwolnij zajęte nowe pole
			sendFieldRequest(board[newPosition.Y][newPosition.X], "tryLeave", traveler.ID, Position{})
			return false
		}
	}
	return false
}

func traveler(id int, seed int64, symbol rune) {
	defer wg.Done()
	rand.Seed(seed)
	position := findUnoccupiedPosition(id)
	traveler := Traveler{
		ID:       id,
		Symbol:   symbol,
		Position: position,
		Steps:    MinSteps + rand.Intn(MaxSteps-MinSteps+1),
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
		switch rand.Intn(4) {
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

		if tryMoveTraveler(&traveler, newPosition) {
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        traveler.ID,
				Position:  traveler.Position,
				Symbol:    traveler.Symbol,
			})
		} else {
			delay := time.Duration(rand.Intn(int(MaxDelay)))
			time.Sleep(delay)
			if tryMoveTraveler(&traveler, newPosition) {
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

func wildling(id int, seed int64, symbol rune) {
	defer wg.Done()
	rand.Seed(seed)
	position := findUnoccupiedPosition(id)
	wildling := Wildling{
		ID:       id,
		Symbol:   symbol,
		Position: position,
		LifeTime: MinTime + time.Duration(rand.Int63n(MaxTime.Milliseconds()-MinTime.Milliseconds()+1)) * time.Millisecond,
	}

	traces := []Trace{{
		Timestamp: time.Since(startTime),
		ID:        wildling.ID,
		Position:  wildling.Position,
		Symbol:    wildling.Symbol,
	}}

	// Zajmij pole
	sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryOccupy", id, Position{})

	time.Sleep(wildling.LifeTime)

	// Opuść pole po śmierci
	sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryLeave", wildling.ID, Position{})

	traces = append(traces, Trace{
		Timestamp: time.Since(startTime),
		ID:        wildling.ID,
		Position:  wildling.Position,
		Symbol:    '.',
	})

	tracesChannel <- traces
}

func wildlingSpawner() {
	symbol := '0'
	for i := 0; i < NrOfWildlings; i++ {
		time.Sleep(SpawnInterval)
		for { 
			if rand.Float64() < SpawnProbability {
				break
			}
			time.Sleep(SpawnInterval)
		}
		id := NrOfTravelers + i
		// Uruchom goroutine dla dzikiego lokatora.
		wg.Add(1) // Zwiększamy WaitGroup, bo odpalamy nową goroutine.
		go wildling(id, time.Now().UnixNano()+int64(id), symbol)
		symbol++
	}
}

func printer() {
	defer wg.Done()
	totalExpectedMessages := NrOfTravelers + NrOfWildlings
	for i := 0; i < totalExpectedMessages; i++ {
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
		fmt.Printf("-1 %d %d %d\n", NrOfTravelers+NrOfWildlings, BoardWidth, BoardHeight)
		startTime = time.Now()

		// Inicjalizacja planszy jako goroutines (serwerów pól)
		board = make([][]*Field, BoardHeight) // Alokacja slice'a o długości BoardHeight
		for y := 0; y < BoardHeight; y++ {
			board[y] = make([]*Field, BoardWidth) // Alokacja slice'a dla każdego wiersza
			for x := 0; x < BoardWidth; x++ {
				field := &Field{
					Position:  Position{X: x, Y: y},
					occupied:  false,
					occupantID: 0,
					requestCh: make(chan FieldRequest),
				}
				board[y][x] = field
				go field.run() // Uruchomienie goroutine dla każdego pola
			}
		}

		wg.Add(NrOfTravelers + 1) // Tylko podróżnicy i wildlingSpawner
		go printer()

		symbol := 'A'
		for i := 0; i < NrOfTravelers; i++ {
			go traveler(i, time.Now().UnixNano()+int64(i), symbol)
			symbol++
		}

		go wildlingSpawner() // Uruchomienie spawnera dzikich lokatorów

		wg.Wait()

		// Zamknięcie kanałów żądań (należy to zrobić po zakończeniu wszystkich goroutines)
		for y := 0; y < BoardHeight; y++ {
			for x := 0; x < BoardWidth; x++ {
				close(board[y][x].requestCh)
			}
		}
		close(tracesChannel)
	}
}
