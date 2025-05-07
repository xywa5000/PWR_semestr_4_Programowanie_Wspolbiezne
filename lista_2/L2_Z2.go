package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Przydział id
// (0; NrOfTravelers - 1)         		-> travelers
// (NrOfTravelers; NrOfWildlings - 1)   -> wildlings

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
	Type        string
	Position    Position // Pozycja, której dotyczy żądanie (zazwyczaj własna pozycja pola)
	ClientID    int      // ID klienta wysyłającego żądanie (np. ID podróżnika lub sąsiedniego pola)
	Symbol      rune     // Dodatkowe dane, np. symbol podróżnika
	RespCh      chan FieldResponse
	NewPosition Position // Dla żądania zmiany pozycji
}

// Typ odpowiedzi od goroutine pola
type FieldResponse struct {
	Success    bool // Czy operacja się powiodła (np. ruch)
	OccupantID int  // ID aktualnego okupanta pola (jeśli zajęte)
}

type WildlingRequest struct {
	RequesterID int
	Action      string
}

type WildlingResponse struct {
	Success bool
}

const (
	// Travelers
	NrOfTravelers    = 10
	MinSteps         = 10
	MaxSteps         = 100
	MinDelay         = 10 * time.Millisecond
	MaxDelay         = 50 * time.Millisecond
	// Wildling
	NrOfWildlings     = 10
	MinTime           = 100 * time.Millisecond
	MaxTime           = 500 * time.Millisecond
	SpawnProbability  = 0.5
	SpawnInterval     = 100 * time.Millisecond
	// Board
	BoardWidth  = 10
	BoardHeight = 10
	// Field
	MaxMoveAttempts  = 3 // Dodana zmienna określająca liczbę prób wejścia
	MoveBlockedWildling = -1 // Kod błędu: ruch zablokowany przez dzikiego lokatora
	MoveBlockedTraveler = -2 // Kod błędu: ruch zablokowany przez innego podróżnika
	MoveBlockedError	= -3 // Kod błędu: nieznany błąd
)

var startTime time.Time
var wg sync.WaitGroup
var tracesChannel = make(chan []Trace, NrOfTravelers+NrOfWildlings)
var board = make([][]*Field, BoardHeight) // Deklaracja bez inicjalizacji w init()

var wildlingRequestChannels = make(map[int]chan WildlingRequest)
var wildlingResponseChannels = make(map[int]chan WildlingResponse)

// Struktura reprezentująca pole i jego "wątek"
type Field struct {
	Position   Position
	occupied   bool
	occupantID int
	requestCh  chan FieldRequest
}

// Funkcja obsługująca logikę pojedynczego pola (serwer)
func (f *Field) run() {
	for req := range f.requestCh {
		switch req.Type {
		case "isOccupied":
			occupied := f.occupied
			occupantID := f.occupantID
			if occupied {
				req.RespCh <- FieldResponse{Success: false, OccupantID: occupantID}
			} else {
				req.RespCh <- FieldResponse{Success: true}
			}
		case "tryOccupy":
			if !f.occupied {
				f.occupied = true
				f.occupantID = req.ClientID
				req.RespCh <- FieldResponse{Success: true, OccupantID: req.ClientID}
			} else {
				req.RespCh <- FieldResponse{Success: false, OccupantID: f.occupantID}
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

func tryMoveTraveler(traveler *Traveler, newPosition Position) int {
	for attempt := 0; attempt < MaxMoveAttempts; attempt++ {
		// Spróbuj zająć docelowe pole
		respNew := sendFieldRequest(board[newPosition.Y][newPosition.X], "tryOccupy", traveler.ID, Position{})
		if respNew.Success {
			// Spróbuj opuścić bieżące pole
			respCurrent := sendFieldRequest(board[traveler.Position.Y][traveler.Position.X], "tryLeave", traveler.ID, Position{})
			if respCurrent.Success {
				traveler.Position = newPosition
				return 1 // Ruch udany
			} else {
				// Jeśli nie udało się opuścić bieżącego pola, zwolnij zajęte nowe pole
				sendFieldRequest(board[newPosition.Y][newPosition.X], "tryLeave", traveler.ID, Position{})
				return MoveBlockedError // Nie można było opuścić starej pozycji
			}
		} else if respNew.OccupantID >= NrOfTravelers {
			// Pole zajęte przez dzikiego lokatora
			return MoveBlockedWildling
		} else if respNew.OccupantID < NrOfTravelers {
			// Pole zajęte przez innego podróżnika, spróbuj ponownie po krótkiej przerwie
			time.Sleep(MaxDelay)
		} else {
			// Inny nieznany przypadek
			return MoveBlockedError
		}
	}
	return MoveBlockedTraveler // Nie udało się zająć pola po wszystkich próbach - blokuje je podróżnik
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

		result := tryMoveTraveler(&traveler, newPosition)
		if result == 1 {
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        traveler.ID,
				Position:  traveler.Position,
				Symbol:    traveler.Symbol,
			})
		} else if result == MoveBlockedWildling {
			// Ruch zmarnowany z powodu dzikiego lokatora
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        traveler.ID,
				Position:  traveler.Position,
				Symbol:    traveler.Symbol, // Pozostaje na miejscu
			})
		} else if result == MoveBlockedTraveler || result == 0 {
			// Nie udało się wejść po próbach na zajęte przez innego podróżnika lub inny błąd
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        traveler.ID,
				Position:  traveler.Position,
				Symbol:    rune(int(traveler.Symbol) + 32),
			})
			break // Podróżnik umiera, kończymy jego ruchy
		}
	}

	tracesChannel <- traces
}

func wildling(id int, seed int64, symbol rune, requestChan <-chan WildlingRequest, responseChan chan<- WildlingResponse) {
	defer wg.Done()
	rand.Seed(seed)
	wildling := Wildling{
		ID:       id,
		Symbol:   symbol,
		Position: findUnoccupiedPosition(id),
		LifeTime: MinTime + time.Duration(rand.Int64n(MaxTime.Milliseconds()-MinTime.Milliseconds()+1)) * time.Millisecond,
	}

	traces := []Trace{{
		Timestamp: time.Since(startTime),
		ID:        wildling.ID,
		Position:  wildling.Position,
		Symbol:    wildling.Symbol,
	}}

	// Zajmij pole
	sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryOccupy", id, Position{})

	lifeTimer := time.NewTimer(wildling.LifeTime)

	for {
		select {
		case <-lifeTimer.C:
			fmt.Printf("Wildling %d umiera na pozycji %v.\n", id, wildling.Position)
			sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryLeave", wildling.ID, Position{})
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        wildling.ID,
				Position:  wildling.Position,
				Symbol:    '.',
			})
			tracesChannel <- traces
			close(requestChan)
			close(responseChan)
			return
		case req := <-requestChan:
			fmt.Printf("Wildling %d otrzymał żądanie od %d: %s\n", id, req.RequesterID, req.Action)
			response := WildlingResponse{Success: false}

			switch req.Action {
			case "move":
				// Tutaj logika próby ruchu
				newPosition := findNewPosition(wildling.Position) // Tymczasowa nowa pozycja
				fmt.Printf("Wildling %d próbuje się ruszyć z %v do %v.\n", id, wildling.Position, newPosition)

				// Opuść stare pole
				sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryLeave", wildling.ID, Position{})

				wildling.Position = newPosition
				fmt.Printf("Wildling %d zmienił pozycję na %v.\n", id, wildling.Position)

				// Zajmij nowe pole
				sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryOccupy", id, Position{})

				traces = append(traces, Trace{
					Timestamp: time.Since(startTime),
					ID:        wildling.ID,
					Position:  wildling.Position,
					Symbol:    wildling.Symbol,
				})
				tracesChannel <- traces
				response.Success = true

			case "die":
				fmt.Printf("Wildling %d otrzymuje rozkaz umarcia.\n", id)
				sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryLeave", wildling.ID, Position{})
				traces = append(traces, Trace{
					Timestamp: time.Since(startTime),
					ID:        wildling.ID,
					Position:  wildling.Position,
					Symbol:    '.',
				})
				tracesChannel <- traces
				response.Success = true
				// Możemy tutaj zakończyć gorutynę natychmiast, jeśli chcemy
				lifeTimer.Stop()
				close(requestChan)
				close(responseChan)
				wg.Done()
				return
			default:
				fmt.Printf("Nieznana akcja: %s\n", req.Action)
			}
			responseChan <- response
		}
	}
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
		requestChan := make(chan WildlingRequest)
		responseChan := make(chan WildlingResponse)
		wildlingRequestChannels[id] = requestChan
		wildlingResponseChannels[id] = responseChan
		wg.Add(1)
		go wildling(id, time.Now().UnixNano()+int64(id), symbol, requestChan, responseChan)
		symbol++
	}
}

func sendWildlingCommand(wildlingID int, requesterID int, action string) (bool, error) {
	reqChan, okReq := wildlingRequestChannels[wildlingID]
	respChan, okResp := wildlingResponseChannels[wildlingID]

	if !okReq || !okResp {
		return false, fmt.Errorf("nie znaleziono wildlinga o ID: %d", wildlingID)
	}

	request := WildlingRequest{
		RequesterID: requesterID,
		Action:      action,
	}

	reqChan <- request
	response := <-respChan
	return response.Success, nil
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
	if BoardHeight*BoardWidth < NrOfTravelers+NrOfWildlings {
		fmt.Println("Niepoprawna liczba podroznikow i dzikich lokatorow!")
	} else {
		fmt.Printf("-1 %d %d %d\n", NrOfTravelers+NrOfWildlings, BoardWidth, BoardHeight)
		startTime = time.Now()

		// Inicjalizacja planszy jako goroutines (serwerów pól)
		board = make([][]*Field, BoardHeight) // Alokacja slice'a o długości BoardHeight
		for y := 0; y < BoardHeight; y++ {
			board[y] = make([]*Field, BoardWidth) // Alokacja slice'a dla każdego wiersza
			for x := 0; x < BoardWidth; x++ {
				field := &Field{
					Position:   Position{X: x, Y: y},
					occupied:   false,
					occupantID: 0,
					requestCh:  make(chan FieldRequest),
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
