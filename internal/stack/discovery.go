package stack

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

var composeFileNames = []string{
	"docker-compose.yml",
	"docker-compose.yaml",
	"compose.yml",
	"compose.yaml",
}

type StacksChangedEvent struct {
	Name string
	Dir  string
}

type Discovery struct {
	stacksDir string
	watcher   *fsnotify.Watcher
}

func NewDiscovery(stacksDir string) (*Discovery, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Discovery{
		stacksDir: stacksDir,
		watcher:   watcher,
	}, nil
}

func (d *Discovery) Scan(_ context.Context) ([]*Stack, error) {
	entries, err := os.ReadDir(d.stacksDir)
	if err != nil {
		return nil, err
	}

	var stacks []*Stack
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		dir := filepath.Join(d.stacksDir, entry.Name())
		composeFile := findComposeFile(dir)
		if composeFile == "" {
			continue
		}

		stacks = append(stacks, &Stack{
			Name:        entry.Name(),
			Dir:         dir,
			ComposeFile: composeFile,
			Enabled:     true,
		})

		// Watch this stack directory
		_ = d.watcher.Add(dir)
	}

	// Watch the root stacks directory for new stacks
	_ = d.watcher.Add(d.stacksDir)

	return stacks, nil
}

func (d *Discovery) Watch(ctx context.Context) <-chan StacksChangedEvent {
	ch := make(chan StacksChangedEvent, 16)
	go func() {
		defer close(ch)
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-d.watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) || event.Has(fsnotify.Write) {
					dir := filepath.Dir(event.Name)
					name := filepath.Base(dir)
					if dir == d.stacksDir {
						name = filepath.Base(event.Name)
					}
					select {
					case ch <- StacksChangedEvent{Name: name, Dir: dir}:
					default:
					}
				}
			case _, ok := <-d.watcher.Errors:
				if !ok {
					return
				}
			}
		}
	}()
	return ch
}

func (d *Discovery) Close() error {
	return d.watcher.Close()
}

func findComposeFile(dir string) string {
	for _, name := range composeFileNames {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			return name
		}
	}
	return ""
}
