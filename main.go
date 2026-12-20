package main

// https://pkg.go.dev/gitlab.com/gomidi/midi#section-documentation
// https://gitlab.com/gomidi/midi/-/tree/master/v2/examples?ref_type=heads

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/drivers"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv" // регистрирует драйвер через init
)

func main() {
	defer midi.CloseDriver()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	in := getMidiDevice()
	if in == nil {
		fmt.Println("invalid device")
		return
	}

	stop, err := midi.ListenTo(in, func(msg midi.Message, timestampms int32) {
		// var bt []byte
		var ch, key, vel uint8
		switch {
		// case msg.GetSysEx(&bt):
		//	fmt.Printf("got sysex: % X\n", bt)
		case msg.GetNoteStart(&ch, &key, &vel):
			// fmt.Printf("starting note %s on channel %v with velocity %v\n", midi.Note(key), ch, vel)
			noteToHotkey(midi.Note(key).String())
		default:
			// ignore
		}
	}, midi.UseSysEx())

	if err != nil {
		fmt.Printf("ERROR: %s\n", err)
		return
	}

	fmt.Println("\nPress Ctrl+C to stop")
	<-sigChan
	stop()
}

func noteToHotkey(note string) {
	switch note {
	case "C3":
		hotkey("ctrl+alt+1")
	case "Db3":
		hotkey("ctrl+alt+2")
	case "D3":
		hotkey("ctrl+alt+3")
	case "Eb3":
		hotkey("ctrl+alt+4")
	default:
		fmt.Println("ignore note", note)
		// ignore
	}
}

func hotkey(key string) {
	fmt.Println("hotkey", key)
	cmd := exec.Command("xdotool", "key", key)
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("error", err)
	}
	fmt.Println(string(out))
}

func getMidiDevice() drivers.In {
	ports := midi.GetInPorts()
	fmt.Println("Choose MIDI device: \n" + ports.String())
	fmt.Print("> ")

	reader := bufio.NewReaderSize(os.Stdin, 1<<10)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	index, err := strconv.Atoi(line)
	if err != nil {
		fmt.Println("invalid input", line, err)
		return nil
	}

	if index < 0 || index >= len(ports) {
		fmt.Println("invalid input", index)
		return nil
	}

	return ports[index]
}
