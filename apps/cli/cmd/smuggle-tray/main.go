package main

import (
	"context"

	"github.com/getlantern/systray"
)

var (
	agentCtx    context.Context
	agentCancel context.CancelFunc
)

func main() {
	agentCtx, agentCancel = context.WithCancel(context.Background())
	systray.Run(onReady, onExit)
}
