package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
	"sort"
)

// Przydział ID
// (1; NrOfTravelers)         																		-> travelers
// (NrOfTravelers + 1; NrOfTravelers + NrOfWildlings)   											-> wildlings
// (NrOfTravelers + NrOfWildlings + 1; NrOfTravelers + NrOfWildlings + BoardWidth * BoardHeight)	-> traps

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
type Field struct {
	Position   Position
	occupied   bool
	occupantID int
	isTrap	   bool
	requestCh  chan FieldRequest
}

type FieldRequest struct {
	Type        string
	Position    Position // Pozycja, której dotyczy żądanie (zazwyczaj własna pozycja pola)
	ClientID    int      // ID klienta wysyłającego żądanie (np. ID podróżnika)
	Symbol      rune     // Dodatkowe dane, np. symbol podróżnika
	Target		int		 // ID targetu zapytania
	RespCh      chan FieldResponse
}

type FieldResponse struct {
	Success    bool // Czy operacja się powiodła
	Msg		   int  // ID aktualnego okupanta pola
}

type WildlingRequest struct {
	RequesterID int
	Action      string
	RespCh      chan WildlingResponse
}

type WildlingResponse struct {
	Success bool
	Msg		int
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
	MinTime           = 300 * time.Millisecond
	MaxTime           = 500 * time.Millisecond
	SpawnProbability  = 0.8
	SpawnInterval     = 50 * time.Millisecond
	// Board
	BoardWidth  = 10
	BoardHeight = 10
	NrOfTraps	= 10
	// TryMove
	MaxMoveAttempts  	= 3  // Zmienna określająca liczbę prób wejścia podróżnika
	MoveAccepted		= 1
	MoveBlocked			= -1 // Kod błędu: bez specyfikacji
	MoveBlockedWildling = -2 // Kod błędu: ruch zablokowany przez dzikiego lokatora
	MoveBlockedTraveler = -3 // Kod błędu: ruch zablokowany przez innego podróżnika
	MoveIntoTrap		= -4 // Kod błędu: ruch na pole z pułapką
	MoveBlockedError	= -5 // Kod błędu: nieznany błąd
)

var startTime time.Time
var wg sync.WaitGroup
var tracesChannel = make(chan []Trace, NrOfTravelers+NrOfWildlings+1)
var board = make([][]*Field, BoardHeight)

var wildlingRequestChannels = make(map[int]chan WildlingRequest)

func (f *Field) run() {
	for req := range f.requestCh {
		switch req.Type {
		case "isOccupied":
			occupied := f.occupied
			occupantID := f.occupantID
			if occupied {
				req.RespCh <- FieldResponse{Success: true, Msg: occupantID}
			} else {
				req.RespCh <- FieldResponse{Success: false}
			}
		case "tryOccupy":
			if !f.occupied {
				f.occupied = true
				f.occupantID = req.ClientID
				if !f.isTrap {
					req.RespCh <- FieldResponse{Success: true, Msg: req.ClientID}
				} else {
					req.RespCh <- FieldResponse{Success: true, Msg: MoveIntoTrap}
				}
			} else {
				req.RespCh <- FieldResponse{Success: false, Msg: f.occupantID}
			}
		case "tryLeave":
			if f.occupied && f.occupantID == req.ClientID {
				f.occupied = false
				f.occupantID = 0
				req.RespCh <- FieldResponse{Success: true}
			} else {
				req.RespCh <- FieldResponse{Success: false}
			}
		case "tryPass":
			if f.occupied && f.occupantID == req.ClientID {
				f.occupantID = req.Target
				req.RespCh <- FieldResponse{Success: true}
			} else {
				req.RespCh <- FieldResponse{Success: false}
			}
		case "isTrap":
			if f.isTrap {
				req.RespCh <- FieldResponse{Success: true}
			} else {
				req.RespCh <- FieldResponse{Success: false}
			}
		default:
			fmt.Printf("ERROR: Nieznane żądanie dla pola %v: %v\n", f.Position, req.Type)
		}
	}
}

func sendFieldRequest(field *Field, reqType string, clientID int, target int) FieldResponse {
	respCh := make(chan FieldResponse)
	field.requestCh <- FieldRequest{
		Type:        reqType,
		Position:    field.Position,
		ClientID:    clientID,
		Target:		 target,
		RespCh:      respCh,
	}
	return <-respCh
}

func move(position *Position) {
	position.X = (position.X + BoardWidth) % BoardWidth
	position.Y = (position.Y + BoardHeight) % BoardHeight
}

func findUnoccupiedPosition(clientID int) Position {
	for {
		
		pos := Position{X: rand.Intn(BoardWidth), Y: rand.Intn(BoardHeight)}
		respOne := sendFieldRequest(board[pos.Y][pos.X], "isTrap", clientID, clientID)
		respTwo := sendFieldRequest(board[pos.Y][pos.X], "tryOccupy", clientID, clientID)
		if !respOne.Success && respTwo.Success {
			return pos
		}
		time.Sleep(5 * time.Millisecond) // Unikaj zapętlenia na pełnej planszy
	}
}

func tryMoveTraveler(traveler *Traveler, newPosition Position) int {
	for attempt := 0; attempt < MaxMoveAttempts; attempt++ {
		// Spróbuj zająć docelowe pole
		respNew := sendFieldRequest(board[newPosition.Y][newPosition.X], "tryOccupy", traveler.ID, traveler.ID)
		if respNew.Success {
			// Spróbuj opuścić bieżące pole
			respCurrent := sendFieldRequest(board[traveler.Position.Y][traveler.Position.X], "tryLeave", traveler.ID, traveler.ID)
			if respCurrent.Success {
				traveler.Position = newPosition
				if respNew.Msg == MoveIntoTrap {
					return MoveIntoTrap // Ruch udany, ale podróżnik wszedł an pole z pułapką
				}
				return MoveAccepted // Ruch udany
			} else {
				// Jeśli nie udało się opuścić bieżącego pola, zwolnij zajęte nowe pole
				sendFieldRequest(board[newPosition.Y][newPosition.X], "tryLeave", traveler.ID, traveler.ID)
				// fmt.Printf("ERROR: MoveBlockedError dla podróżnika: %d\n", traveler.ID)
				return MoveBlockedError // Nie można było opuścić starej pozycji
			}
		} else if respNew.Msg > NrOfTravelers && respNew.Msg <= NrOfTravelers + NrOfWildlings {
			// Pole zajęte przez dzikiego lokatora
			respWildling := sendWildlingRequest(respNew.Msg, traveler.ID, "tryMove")
			if respWildling.Success {
				respCurrent := sendFieldRequest(board[traveler.Position.Y][traveler.Position.X], "tryLeave", traveler.ID, traveler.ID)
				if respCurrent.Success {
					traveler.Position = newPosition
					return MoveAccepted // Ruch udany
				} else {
					// Jeśli nie udało się opuścić bieżącego pola, zwolnij zajęte nowe pole
					sendFieldRequest(board[newPosition.Y][newPosition.X], "tryLeave", traveler.ID, traveler.ID)
					// fmt.Printf("ERROR: MoveBlockedError dla podróżnika: %d\n", traveler.ID)
					return MoveBlockedError // Nie można było opuścić starej pozycji
				}
			}
			return MoveBlockedWildling
		} else if respNew.Msg <= NrOfTravelers && respNew.Msg > 0 {
			// Pole zajęte przez innego podróżnika, spróbuj ponownie po krótkiej przerwie
			time.Sleep(MaxDelay)
		} else {
			// Inny nieznany przypadek
			// fmt.Printf("ERROR: MoveBlockedError dla podróżnika: %d\n", traveler.ID)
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

		move(&newPosition)

		result := tryMoveTraveler(&traveler, newPosition)
		if result == MoveAccepted {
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
		} else if result == MoveIntoTrap {
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        traveler.ID,
				Position:  traveler.Position,
				Symbol:    rune(int(traveler.Symbol) + 32),
			})
			time.Sleep(MaxDelay)
			sendFieldRequest(board[traveler.Position.Y][traveler.Position.X], "tryLeave", traveler.ID, traveler.ID)
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        traveler.ID,
				Position:  traveler.Position,
				Symbol:    '#',
			})
			break // Podróżnik umiera, kończymy jego ruchy
		} else if result == MoveBlockedTraveler || result == MoveBlockedError {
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

func tryMoveWildling(wildling *Wildling, target int) int {
	neighbors := [4]Position{
		{X: wildling.Position.X + 1, Y: wildling.Position.Y},
		{X: wildling.Position.X - 1, Y: wildling.Position.Y},
		{X: wildling.Position.X, Y: wildling.Position.Y + 1},
		{X: wildling.Position.X, Y: wildling.Position.Y - 1},
	}
	indices := rand.Perm(len(neighbors))

	for _, i := range indices {
		newPosition := Position{neighbors[i].X, neighbors[i].Y}
		move(&newPosition)
		respNew := sendFieldRequest(board[newPosition.Y][newPosition.X], "tryOccupy", wildling.ID, wildling.ID)
		if respNew.Success {
			respCurrent := sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryPass", wildling.ID, target) //?
			if respCurrent.Success {
				wildling.Position = newPosition
				if respNew.Msg == MoveIntoTrap {
					return MoveIntoTrap // Ruch udany, ale diki lokator wszedł an pole z pułapką
				}
				return MoveAccepted // Ruch udany
			} else {
				sendFieldRequest(board[newPosition.Y][newPosition.X], "tryLeave", wildling.ID, wildling.ID)
				// fmt.Printf("ERROR: MoveBlockedError dla dzikiego lokatora: %d\n", wildling.ID)
				return MoveBlockedError
			}
		}
	}
	return MoveBlocked
}

func wildling(id int, seed int64, symbol rune, requestChan <-chan WildlingRequest) {
	defer wg.Done()
	rand.Seed(seed)
	wildling := Wildling{
		ID:       id,
		Symbol:   symbol,
		Position: findUnoccupiedPosition(id),
		LifeTime: MinTime + time.Duration(rand.Int63n(MaxTime.Milliseconds()-MinTime.Milliseconds()+1)) * time.Millisecond,
	}

	traces := []Trace{{
		Timestamp: time.Since(startTime),
		ID:        wildling.ID,
		Position:  wildling.Position,
		Symbol:    wildling.Symbol,
	}}

	lifeTimer := time.NewTimer(wildling.LifeTime)

	for {
		select {
		case <-lifeTimer.C:
			// Dziki lokator umiera po upływie czasu
			sendFieldRequest(board[wildling.Position.Y][wildling.Position.X], "tryLeave", wildling.ID, wildling.ID)
			traces = append(traces, Trace{
				Timestamp: time.Since(startTime),
				ID:        wildling.ID,
				Position:  wildling.Position,
				Symbol:    '.',
			})
			tracesChannel <- traces
			return
		case req := <-requestChan:
			response := WildlingResponse{Success: false}
			switch req.Action {
			case "tryMove":
				result := tryMoveWildling(&wildling, req.RequesterID)
				if result == MoveAccepted {
					traces = append(traces, Trace{
						Timestamp: time.Since(startTime),
						ID:        wildling.ID,
						Position:  wildling.Position,
						Symbol:    wildling.Symbol,
					})
					response.Success = true
				} else if result == MoveBlocked {
					response.Success = false
				} else if result == MoveBlockedError {
					response.Success = false
				} else if result == MoveIntoTrap {
					response.Success = true
					traces = append(traces, Trace{
						Timestamp: time.Since(startTime),
						ID:        wildling.ID,
						Position:  wildling.Position,
						Symbol:    '+',
					})
					time.Sleep(1 * time.Millisecond)
					req.RespCh <- response
					time.Sleep(MaxDelay)
					traces = append(traces, Trace{
						Timestamp: time.Since(startTime),
						ID:        wildling.ID,
						Position:  wildling.Position,
						Symbol:    '#',
					})
					tracesChannel <- traces
					return
				}
			default:
				fmt.Printf("ERROR: Nieznana akcja: %s\n", req.Action)
			}
			time.Sleep(1 * time.Millisecond)
			req.RespCh <- response

		}
	}
}

func wildlingsSpawner() {
	symbol := '0'
	for i := 1; i <= NrOfWildlings; i++ {
		time.Sleep(SpawnInterval)
		for {
			if rand.Float64() < SpawnProbability {
				break
			}
			time.Sleep(SpawnInterval)
		}
		id := NrOfTravelers + i
		requestChan := make(chan WildlingRequest)
		wildlingRequestChannels[id] = requestChan
		wg.Add(1)
		go wildling(id, time.Now().UnixNano()+int64(id), symbol, requestChan)
		symbol++
	}
}

func sendWildlingRequest(wildlingID int, requesterID int, action string) WildlingResponse {
	reqChan, okReq := wildlingRequestChannels[wildlingID]
	respCh := make(chan WildlingResponse)
	if !okReq  {
		fmt.Printf("ERROR: Wildling chanel not found!")
		return WildlingResponse{Success: false, Msg: 0}
	}

	reqChan <- WildlingRequest{
		RequesterID: requesterID,
		Action:      action,
		RespCh:		 respCh,
	}
	return <-respCh
}

func trapsSpawner(n int, s int) ([]int, error) {
	if n > s {
		return nil, fmt.Errorf("n (%d) cannot be greater than s (%d)", n, s)
	}
	if n < 0 || s < 0 {
		return nil, fmt.Errorf("n and s must be non-negative")
	}
	if n == 0 {
		return []int{}, nil
	}

	rand.Seed(time.Now().UnixNano())
	result := make([]int, n)
	drawn := make(map[int]bool)
	count := 0

	for count < n {
		number := rand.Intn(s)
		if !drawn[number] {
			result[count] = number
			drawn[number] = true
			count++
		}
	}

	sort.Ints(result)
	return result, nil
}

func printer() {
	defer wg.Done()
	totalExpectedMessages := NrOfTravelers + NrOfWildlings + 1
	for i := 0; i < totalExpectedMessages; i++ {
		traces := <-tracesChannel
		for _, trace := range traces {
			fmt.Printf("%.3f %d %d %d %c\n",
				trace.Timestamp.Seconds(), trace.ID - 1, trace.Position.X, trace.Position.Y, trace.Symbol)
		}
	}
}

func main() {
	if BoardHeight*BoardWidth < NrOfTravelers+NrOfWildlings+NrOfTraps {
		fmt.Println("ERROR: Zbyt duża liczba podrózników w stosunku do planszy!")
	} else if NrOfTravelers > 26 || NrOfTravelers < 0 {
		fmt.Println("ERROR: Nieprawidłowa liczba podróżników!")
	} else if NrOfWildlings > 10 || NrOfWildlings < 0 {
		fmt.Println("ERROR: Nieprawidłowa liczba dzikich lokatorów!")
	} else if NrOfTraps < 0 {
		fmt.Println("ERROR: Nieprawidłowa liczba pułapek!")
	} else if BoardHeight < 1 || BoardWidth < 1 {
		fmt.Println("ERROR: Nieprawidłowy rozmiar planszy!")
	} else {
		fmt.Printf("-1 %d %d %d\n", NrOfTravelers+NrOfWildlings+NrOfTraps, BoardWidth, BoardHeight)
		
		// Inicjalizacja generatora liczb losowych
		rand.Seed(time.Now().UnixNano())

		startTime = time.Now()

		trapsIndices, err := trapsSpawner(NrOfTraps, BoardHeight*BoardWidth)
		if err != nil {
			fmt.Println("ERROR: Błąd generowania losowych indeksów:", err)
			return
		}
		//fmt.Println("Indeksy pułapek:", trapsIndices)

		// Inicjalizacja planszy jako goroutines (serwerów pól)
		board = make([][]*Field, BoardHeight) // Alokacja slice'a o długości BoardHeight
		for y := 0; y < BoardHeight; y++ {
			board[y] = make([]*Field, BoardWidth) // Alokacja slice'a dla każdego wiersza
			for x := 0; x < BoardWidth; x++ {
				field := &Field{
					Position:   Position{X: x, Y: y},
					occupied:   false,
					occupantID: 0,
					isTrap:		false,
					requestCh:  make(chan FieldRequest),
				}
				board[y][x] = field
				go field.run() // Uruchomienie goroutine dla każdego pola
			}
		}

		tracesOfTraps := []Trace{}

		// Ustawienie pułapek na planszy
		for i, index := range trapsIndices {
			y := index / BoardWidth
			x := index % BoardWidth
			if y < BoardHeight && x < BoardWidth {
				board[y][x].isTrap = true
				//fmt.Printf("Pułapka ustawiona na polu [%d][%d] (indeks: %d)\n", y, x, index)
				tracesOfTraps = append(tracesOfTraps, Trace{
					Timestamp: time.Since(startTime),
					ID:        i + NrOfTravelers + NrOfWildlings + 1,
					Position:  Position{X: x, Y: y},
					Symbol:    '#',
				})
			} else {
				fmt.Printf("ERROR: Wygenerowany indeks pułapki %d jest poza zakresem planszy.\n", index)
			}
		}
		tracesChannel <- tracesOfTraps

		wg.Add(NrOfTravelers + 1) // Tylko podróżnicy i wildlingsSpawner
		go printer()

		symbol := 'A'
		for i := 1; i <= NrOfTravelers; i++ {
			go traveler(i, time.Now().UnixNano()+int64(i), symbol)
			symbol++
		}

		go wildlingsSpawner() // Uruchomienie spawnera dzikich lokatorów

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
