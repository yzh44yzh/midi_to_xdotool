package main

// https://pkg.go.dev/gitlab.com/gomidi/midi#section-documentation
// https://gitlab.com/gomidi/midi/-/tree/master/v2/examples?ref_type=heads

import (
	"fmt"

	"gitlab.com/gomidi/midi/v2"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv" // регистрирует драйвер через init
)

func main() {
	defer midi.CloseDriver()

	fmt.Println("out ports: \n" + midi.GetOutPorts().String())
	fmt.Println("in ports: \n" + midi.GetInPorts().String())
}
