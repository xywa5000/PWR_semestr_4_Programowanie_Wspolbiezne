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
	LocalSection    ProcessState = iota // f[i] = 0 (implicitly, when not in protocol)
	EntryProtocol_1                     // f[i] = 1 (Standing outside waiting room)
	EntryProtocol_2                     // f[i] = 2 (Waiting for other processes to enter)
	EntryProtocol_3                     // f[i] = 3 (Standing in doorway)
	EntryProtocol_4                     // f[i] = 4 (The door is closed)
	CriticalSection                     // In the critical section
	ExitProtocol                        // In the exit protocol
)

var stateNames = []string{
	"Local_Section",
	"Entry_Protocol_1",
	"Entry_Protocol_2",
	"Entry_Protocol_3",
	"Entry_Protocol_4",
	"Critical_Section",
	"Exit_Protocol",
}

// flag represents the state of each process, as per Szymański's algorithm.
// Now using a regular int32 array, protected by a mutex.
var flag [NrOfProcesses]int32
var flagMutex sync.Mutex // Mutex to protect access to the 'flag' array

var wg sync.WaitGroup
var startTime time.Time

// Position for tracing, similar to the original template.
type Position struct {
	X, Y int
}

// Trace for logging process states.
type Trace struct {
	Timestamp float64
	ID        int
	Position  Position
	Symbol    rune
}

func nowSeconds() float64 {
	return float64(time.Since(startTime).Nanoseconds()) / 1e9
}

func printTrace(t Trace) {
	fmt.Printf("%.6f %2d %2d %2d %c\n", t.Timestamp, t.ID, t.Position.X, t.Position.Y, t.Symbol)
}

func runProcess(id int, symbol rune) {
	defer wg.Done()
	r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
	cycles := MinSteps + r.Intn(MaxSteps-MinSteps+1)

	trace := func(state ProcessState, flagValue int32) {
		pos := Position{X: id, Y: int(state)}
		t := Trace{
			Timestamp: nowSeconds(),
			ID:        id,
			Position:  pos,
			Symbol:    symbol,
		}
		flagMutex.Lock()
		flag[id] = flagValue
		flagMutex.Unlock()
		printTrace(t)
	}

	for i := 0; i < cycles; i++ {
		// Local Section
		time.Sleep(MinDelay + time.Duration(r.Int63n(int64(MaxDelay-MinDelay))))
		trace(LocalSection, 0) // Implicitly 0 when in Local Section

		trace(EntryProtocol_1, 1)

		for {
			allClear := true
			flagMutex.Lock() // Acquire lock to read all flags
			for j := 0; j < NrOfProcesses; j++ {
				if j == id {
					continue
				}
				val := flag[j]
				if val != 0 && val != 1 && val != 2 {
					allClear = false
					break
				}
			}
			flagMutex.Unlock() // Release lock
			if allClear {
				break
			}
			time.Sleep(MinDelay / 2) // Small delay to prevent busy-waiting too aggressively
		}

		trace(EntryProtocol_3, 3)

		anyFlagOne := false
		flagMutex.Lock() // Acquire lock to read all flags
		for j := 0; j < NrOfProcesses; j++ {
			if j == id {
				continue
			}
			if flag[j] == 1 {
				anyFlagOne = true
				break
			}
		}
		flagMutex.Unlock() // Release lock

		if anyFlagOne {
			trace(EntryProtocol_2, 2)
			for {
				anyFlagFour := false
				flagMutex.Lock() // Acquire lock to read all flags
				for j := 0; j < NrOfProcesses; j++ {
					if j == id {
						continue
					}
					if flag[j] == 4 {
						anyFlagFour = true
						break
					}
				}
				flagMutex.Unlock() // Release lock
				if anyFlagFour {
					break
				}
				time.Sleep(MinDelay / 2) // Small delay
			}
		}

		trace(EntryProtocol_4, 4)

		for {
			allLowerClear := true
			flagMutex.Lock() // Acquire lock to read all flags
			for j := 0; j < id; j++ {
				val := flag[j]
				if val != 0 && val != 1 {
					allLowerClear = false
					break
				}
			}
			flagMutex.Unlock() // Release lock
			if allLowerClear {
				break
			}
			time.Sleep(MinDelay / 2) // Small delay
		}

		// Critical Section
		trace(CriticalSection, 4) // Flag is still 4 in Critical Section
		time.Sleep(MinDelay + time.Duration(r.Int63n(int64(MaxDelay-MinDelay))))

		// Exit Protocol
		trace(ExitProtocol, 4) 

		for {
			allHigherClear := true
			flagMutex.Lock() // Acquire lock to read all flags
			for j := id + 1; j < NrOfProcesses; j++ {
				val := flag[j]
				if val != 0 && val != 1 && val != 4 {
					allHigherClear = false
					break
				}
			}
			flagMutex.Unlock() // Release lock
			if allHigherClear {
				break
			}
			time.Sleep(MinDelay / 2) // Small delay
		}

		trace(LocalSection, 0)
	}
}

func main() {
	startTime = time.Now()

	flagMutex.Lock() // Protect initialization of flags
	for i := 0; i < NrOfProcesses; i++ {
		flag[i] = 0
	}
	flagMutex.Unlock()

	symbol := 'A'
	for i := 0; i < NrOfProcesses; i++ {
		wg.Add(1)
		go runProcess(i, symbol)
		symbol++
	}

	wg.Wait()

	fmt.Printf("-1 %d %d %d ", NrOfProcesses, NrOfProcesses, len(stateNames))
	for _, name := range stateNames {
		fmt.Printf("%s;", name)
	}
	fmt.Printf("\n")
}