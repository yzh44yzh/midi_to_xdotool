package main

// https://pkg.go.dev/gitlab.com/gomidi/midi#section-documentation
// https://gitlab.com/gomidi/midi/-/tree/master/v2/examples?ref_type=heads

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"gitlab.com/gomidi/midi/v2"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv" // регистрирует драйвер через init
)

func main() {
	defer midi.CloseDriver()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	device := "MPD218"

	in, err := midi.FindInPort(device)
	if err != nil {
		fmt.Println("can't find", device)
		return
	}

	stop, err := midi.ListenTo(in, func(msg midi.Message, timestampms int32) {
		var bt []byte
		var ch, key, vel uint8
		switch {
		case msg.GetSysEx(&bt):
			fmt.Printf("got sysex: % X\n", bt)
		case msg.GetNoteStart(&ch, &key, &vel):
			fmt.Printf("starting note %s on channel %v with velocity %v\n", midi.Note(key), ch, vel)
		case msg.GetNoteEnd(&ch, &key):
			fmt.Printf("ending note %s on channel %v\n", midi.Note(key), ch)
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

func listMidiDevices() {
	defer midi.CloseDriver()

	fmt.Println("out ports: \n" + midi.GetOutPorts().String())
	fmt.Println("in ports: \n" + midi.GetInPorts().String())
}
