package main

import (
	"audio_recorder/internal/audio"
	"audio_recorder/internal/pulse"
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	monitors, err := pulse.ListMonitor()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n Monitor Available :")
	fmt.Println("-----------------------------------")
	for i, m := range monitors {
		fmt.Printf("%2d %s ID:%s\n", i+1, m.Driver, m.ID)
		fmt.Printf("Name: %s\n", m.Name)
		fmt.Printf("Sample: %s  //  State: %s\n", m.Sample, m.State)
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Write the number of the monitor or press ENTER for recording default source\n")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	inputIdx, err := strconv.Atoi(input)
	if err != nil || inputIdx < 1 || inputIdx > len(monitors) {
		fmt.Print("recording the default monitor\n")
		inputIdx = 1
	}

	selected := monitors[inputIdx-1]
	fmt.Printf("recording (%s)\n", selected.Name)

	fmt.Print("Type 'stop' for cancel the record\n")

	audio.StartRecord(selected)

	stopChan := make(chan bool)

	go func() {
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		if strings.TrimSpace(input) == "stop" {
			stopChan <- true
		}
	}()

	if <-stopChan {
		audio.StopRecord()
	}
}
