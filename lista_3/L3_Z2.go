package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	NrOfProcesses = 15
	MinSteps      = 50
	MaxSteps      = 100
	MinDelay      = 10 * time.Millisecond
	MaxDelay      = 50 * time.Millisecond
)

type ProcessState int

const (
	LocalSection ProcessState = iota
	EntryProtocol
	CriticalSection
	ExitProtocol
)

var stateNames = []string{"Local_Section", "Entry_Protocol", "Critical_Section", "Exit_Protocol"}

type Position struct {
	X, Y int
}

type Trace struct {
	Timestamp float64
	ID        int
	Position  Position
	Symbol    rune
}

var choosing [NrOfProcesses]bool
var ticket [NrOfProcesses]int
var ticketMutex sync.Mutex
var wg sync.WaitGroup

var maxTicket int
var maxTicketMutex sync.Mutex

var startTime time.Time

func nowSeconds() float64 {
	return float64(time.Since(startTime).Nanoseconds()) / 1e9
}

func printTrace(t Trace) {
	fmt.Printf("%.6f %2d %2d %2d %c\n", t.Timestamp, t.ID, t.Position.X, t.Position.Y, t.Symbol)
}

func runProcess(id int, symbol rune) {
	defer wg.Done()
	r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
	steps := MinSteps + r.Intn(MaxSteps-MinSteps+1)
	pos := Position{X: id, Y: int(LocalSection)}

	var localMaxTicket int

	trace := func(state ProcessState) {
		pos.Y = int(state)
		t := Trace{
			Timestamp: nowSeconds(),
			ID:        id,
			Position:  pos,
			Symbol:    symbol,
		}
		printTrace(t)
	}

	for i := 0; i < steps / 4; i++ {
		time.Sleep(MinDelay + time.Duration(r.Int63n(int64(MaxDelay-MinDelay))))

		// Entry section
		trace(EntryProtocol)
		choosing[id] = true
		maxT := 0
		for i := 0; i < NrOfProcesses; i++ {
			if ticket[i] > maxT {
				maxT = ticket[i]
			}
		}
		ticket[id] = maxT + 1
		localMaxTicket = max(localMaxTicket, ticket[id])
		choosing[id] = false

		for j := 0; j < NrOfProcesses; j++ {
			if j == id {
				continue
			}
			for choosing[j] {
			}
			for {
				if ticket[j] == 0 ||
					ticket[j] > ticket[id] ||
					(ticket[j] == ticket[id] && j > id) {
					break
				}
			}
		}

		// Critical section
		trace(CriticalSection)
		time.Sleep(MinDelay + time.Duration(r.Int63n(int64(MaxDelay-MinDelay))))

		// Exit section
		trace(ExitProtocol)
		ticket[id] = 0
		time.Sleep(MinDelay + time.Duration(r.Int63n(int64(MaxDelay-MinDelay))))

		// Local section
		trace(LocalSection)
	}

	// Update global max ticket
	maxTicketMutex.Lock()
	if localMaxTicket > maxTicket {
		maxTicket = localMaxTicket
	}
	maxTicketMutex.Unlock()
}

func main() {
	startTime = time.Now()

	symbol := 'A'
	for i := 0; i < NrOfProcesses; i++ {
		wg.Add(1)
		go runProcess(i, symbol)
		symbol++
	}

	wg.Wait()

	fmt.Printf("-1 %d %d %d ", NrOfProcesses, NrOfProcesses, 4)
	for _, name := range stateNames {
		fmt.Printf("%s;", name)
	}
	fmt.Printf("MAX_TICKET=%d;\n", maxTicket)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
