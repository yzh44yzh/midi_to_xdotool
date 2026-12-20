package main

// https://pkg.go.dev/gitlab.com/gomidi/midi#section-documentation
// https://gitlab.com/gomidi/midi/-/tree/master/v2/examples?ref_type=heads

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"gopkg.in/yaml.v3"

	"gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/drivers"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv" // регистрирует драйвер через init
)

type Config struct {
	MidiDevice   string    `yaml:"midi-device"`
	MidiMappings []Mapping `yaml:"midi-mappings"`
}

type Mapping struct {
	Note string `yaml:"note"`
	Keys []string `yaml:"keys"`
}

func main() {
	configPath := flag.String("c", "config.yaml", "path to config file")
	flag.Parse()

	data, err1 := os.ReadFile(*configPath)
	if err1 != nil {
		panic(fmt.Sprintf("Can't read config: %v", err1))
	}

	var config Config
	err2 := yaml.Unmarshal(data, &config)
	if err2 != nil {
		panic(fmt.Sprintf("Can't parse config: %v", err2))
	}

	defer midi.CloseDriver()

	in, err3 := midi.FindInPort(config.MidiDevice)
	if err3 != nil {
		in := getMidiDevice()
		if in == nil {
			panic("invalid device")
		}
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	stop, err := midi.ListenTo(in, func(msg midi.Message, timestampms int32) {
		// var bt []byte
		var ch, key, vel uint8
		switch {
		// case msg.GetSysEx(&bt):
		//	fmt.Printf("got sysex: % X\n", bt)
		case msg.GetNoteStart(&ch, &key, &vel):
			// fmt.Printf("starting note %s on channel %v with velocity %v\n", midi.Note(key), ch, vel)
			noteToHotkey(midi.Note(key).String(), config.MidiMappings)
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

func noteToHotkey(inputNote string, mappings []Mapping) {
	for _, mapping := range mappings {
		if inputNote == mapping.Note {
			fmt.Println(inputNote, mapping.Keys)
			for _, key := range mapping.Keys {
				hotkey(key)
			}
			return
		}
	}
	fmt.Println(inputNote, "no key")
}

func hotkey(key string) {
	cmd := exec.Command("xdotool", "key", key)
	_, err := cmd.Output()
	if err != nil {
		fmt.Println("error", err)
	}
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
