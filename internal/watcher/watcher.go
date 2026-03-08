package watcher

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	watcher *fsnotify.Watcher
	root    string
}

func New(root string) (*Watcher, error) {

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		watcher: w,
		root:    root,
	}, nil
}

func shouldIgnore(path string) bool {

	ignore := []string{
		".git",
		"node_modules",
		".idea",
		".vscode",
		"bin",
	}

	for _, i := range ignore {
		if strings.Contains(path, i) {
			return true
		}
	}

	return false
}

func (w *Watcher) registerAll() error {

	return filepath.Walk(w.root, func(path string, info os.FileInfo, err error) error {

		if err != nil {
			return nil
		}

		if info.IsDir() && !shouldIgnore(path) {

			slog.Info("watching directory", "dir", path)

			w.watcher.Add(path)
		}

		return nil
	})
}

func (w *Watcher) Start(events chan bool) error {

	err := w.registerAll()
	if err != nil {
		return err
	}

	go func() {

		for {

			select {

			case event := <-w.watcher.Events:

				if shouldIgnore(event.Name) {
					continue
				}

				if event.Op&fsnotify.Create != 0 {

					info, err := os.Stat(event.Name)

					if err == nil && info.IsDir() {

						slog.Info("new folder detected", "dir", event.Name)

						w.watcher.Add(event.Name)
					}
				}

				if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove) != 0 {

					slog.Info("file change detected", "file", event.Name)

					events <- true
				}

			case err := <-w.watcher.Errors:

				slog.Error("watcher error", "error", err)
			}
		}
	}()

	return nil
}