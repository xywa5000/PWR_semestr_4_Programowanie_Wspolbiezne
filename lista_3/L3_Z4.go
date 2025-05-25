package main

import (
	"fmt"
	"math/rand"
	"time"
)

const (
	NrOfProcesses = 2 // !important
	MinSteps      = 50
	MaxSteps      = 100
	MinDelay      = 10 * time.Millisecond
	MaxDelay      = 50 * time.Millisecond
	MaxTraces     = 200
)

type ProcessState int

const (
	LocalSection ProcessState = iota
	EntryProtocol
	CriticalSection
	ExitProtocol
)

var processStates = []ProcessState{
	LocalSection, EntryProtocol, CriticalSection, ExitProtocol,
}

type Position struct {
	X int
	Y int
}

type Trace struct {
	TimeStamp time.Duration
	Id        int
	Position  Position
	Symbol    rune
}

// Współdzielone zmienne algorytmu Dekkera
var (
	flag     [2]bool
	turn     = 0
	traces   [2][MaxTraces]Trace
	counts   [2]int
	done     [2]bool
	startTime time.Time
)

func recordTrace(id int, symbol rune, state ProcessState) {
	count := counts[id]
	if count >= MaxTraces {
		return
	}
	traces[id][count] = Trace{
		TimeStamp: time.Since(startTime),
		Id:        id,
		Position: Position{
			X: id,
			Y: int(state),
		},
		Symbol: symbol,
	}
	counts[id]++
}

func runProcess(id int, symbol rune, seed int64) {
	rnd := rand.New(rand.NewSource(seed))
	steps := MinSteps + rnd.Intn(MaxSteps-MinSteps)

	recordTrace(id, symbol, LocalSection)

	for i := 0; i < steps/4; i++ {
		time.Sleep(randomDelay(rnd))

		// Entry protocol
		recordTrace(id, symbol, EntryProtocol)
		flag[id] = true
		for flag[1-id] {
			if turn != id {
				flag[id] = false
				for turn != id {
					time.Sleep(MinDelay / 2)
				}
				flag[id] = true
			}
		}

		// Critical section
		recordTrace(id, symbol, CriticalSection)
		time.Sleep(randomDelay(rnd) / 2)

		// Exit protocol
		recordTrace(id, symbol, ExitProtocol)
		turn = 1 - id
		flag[id] = false
		time.Sleep(randomDelay(rnd) / 2)

		// Local section
		recordTrace(id, symbol, LocalSection)
	}

	done[id] = true
}

func randomDelay(r *rand.Rand) time.Duration {
	return MinDelay + time.Duration(r.Float64()*float64(MaxDelay-MinDelay))
}

func printTrace(trace Trace) {
	fmt.Printf("%.6f %d %d %d %c\n",
		trace.TimeStamp.Seconds(),
		trace.Id,
		trace.Position.X,
		trace.Position.Y,
		trace.Symbol)
}

func main() {
	startTime = time.Now()

	symbol := 'A'
	seeds := []int64{time.Now().UnixNano(), time.Now().UnixNano() + 100000}
	for i := 0; i < NrOfProcesses; i++ {
		go runProcess(i, symbol, seeds[i])
		symbol++
	}

	// Busy wait
	for !(done[0] && done[1]) {
		time.Sleep(10 * time.Millisecond)
	}

	// Print traces
	for i := 0; i < NrOfProcesses; i++ {
		for j := 0; j < counts[i]; j++ {
			printTrace(traces[i][j])
		}
	}

	// Board header
	fmt.Printf("-1 %d %d %d ", NrOfProcesses, NrOfProcesses, len(processStates))
	for _, s := range processStates {
		fmt.Print(stateToString(s), ";")
	}
	fmt.Println("EXTRA_LABEL;")
}

func stateToString(state ProcessState) string {
	switch state {
	case LocalSection:
		return "Local_Section"
	case EntryProtocol:
		return "Entry_Protocol"
	case CriticalSection:
		return "Critical_Section"
	case ExitProtocol:
		return "Exit_Protocol"
	default:
		return "Unknown"
	}
}
