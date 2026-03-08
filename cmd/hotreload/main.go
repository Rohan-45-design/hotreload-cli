package main

import (
	"flag"
	"log/slog"
	"os"
	"time"

	"hotreload/internal/build"
	"hotreload/internal/debounce"
	"hotreload/internal/process"
	"hotreload/internal/queue"
	"hotreload/internal/watcher"
)

func main() {

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	root := flag.String("root", ".", "project root")
	buildCmd := flag.String("build", "", "build command")
	execCmd := flag.String("exec", "", "run command")

	flag.Parse()

	builder := build.New(*buildCmd)
	proc := process.NewManager()
	deb := debounce.New(300 * time.Millisecond)
	queue := &queue.Queue{}

	w, err := watcher.New(*root)
	if err != nil {
		panic(err)
	}

	events := make(chan bool)

	err = w.Start(events)
	if err != nil {
		panic(err)
	}

	rebuild := func() {

		if !queue.Start() {
			builder.Cancel()
			return
		}

		defer queue.Done()

		slog.Info("rebuild triggered")

		proc.Stop()

		err := builder.Run()
		if err != nil {
			slog.Error("build failed", "error", err)
			return
		}

		err = proc.Start(*execCmd)
		if err != nil {
			slog.Error("server start failed", "error", err)
		}
	}

	rebuild()

	for {

		select {

		case <-events:

			deb.Run(rebuild)
		}
	}
}