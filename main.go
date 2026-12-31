package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/pritunl/pritunl-endpoint/check"
	"github.com/pritunl/pritunl-endpoint/config"
	"github.com/pritunl/pritunl-endpoint/constants"
	"github.com/pritunl/pritunl-endpoint/endpoint"
	"github.com/pritunl/pritunl-endpoint/input"
	"github.com/pritunl/pritunl-endpoint/kmsg"
	"github.com/pritunl/pritunl-endpoint/logging"
	"github.com/pritunl/pritunl-endpoint/state"
	"github.com/pritunl/pritunl-endpoint/telemetry"
	"github.com/pritunl/tools/logger"
)

// TODO smartctl monitor

const help = `
Usage: pritunl-endpoint COMMAND

Commands:
  version   Show version
  start     Start endpoint service
  register  Get default administrator password
`

func main() {
	defer time.Sleep(500 * time.Millisecond)

	flag.Usage = func() {
		fmt.Println(help)
	}

	flag.Parse()

	logger.Init(
		logger.SetMaxLimit(2*time.Hour),
		logger.SetIcons(true),
	)

	logging.Init()

	telemetry.Mode = telemetry.Endpoint

	switch flag.Arg(0) {
	case "start":
		err := config.Init()
		if err != nil {
			panic(err)
		}

		err = endpoint.Init()
		if err != nil {
			panic(err)
		}

		state.Register()
		kmsg.Register()
		check.Register()

		input.Run()

		return
	case "version":
		fmt.Printf("pritunl-endpoint v%s\n", constants.Version)
		return
	case "register":
		err := config.Init()
		if err != nil {
			panic(err)
		}

		err = endpoint.RegisterCmd()
		if err != nil {
			panic(err)
		}

		return
	}

	fmt.Println(help)
}
