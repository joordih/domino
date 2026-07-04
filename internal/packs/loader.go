package packs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	packsdata "github.com/jordih/domino/packs"
	"gopkg.in/yaml.v3"
)

type Loader struct {
	packs map[string]*Pack
	ext   map[string]*Pack
}

func NewLoader() (*Loader, error) {
	l := &Loader{
		packs: make(map[string]*Pack),
		ext:   make(map[string]*Pack),
	}
	if err := l.loadEmbedded(); err != nil {
		return nil, err
	}
	return l, nil
}

func NewLoaderWithRoot(root string) (*Loader, error) {
	l, err := NewLoader()
	if err != nil {
		return nil, err
	}
	userDir := filepath.Join(root, ".epicenter", "packs")
	if info, err := os.Stat(userDir); err == nil && info.IsDir() {
		if err := l.loadDir(userDir); err != nil {
			return nil, err
		}
	}
	return l, nil
}

func (l *Loader) loadEmbedded() error {
	return fs.WalkDir(packsdata.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if filepath.Base(path) != "pack.yaml" {
			return nil
		}
		data, err := packsdata.FS.ReadFile(path)
		if err != nil {
			return err
		}
		dir := filepath.Dir(path)
		return l.registerPack(data, "embedded:"+dir)
	})
}

func (l *Loader) loadDir(root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if filepath.Base(path) != "pack.yaml" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return l.registerPack(data, filepath.Dir(path))
	})
}

func (l *Loader) registerPack(data []byte, dir string) error {
	var p Pack
	if err := yaml.Unmarshal(data, &p); err != nil {
		return fmt.Errorf("parse pack in %s: %w", dir, err)
	}
	p.Dir = dir
	l.packs[p.Name] = &p
	for _, ext := range p.Extensions {
		l.ext[strings.ToLower(ext)] = &p
	}
	return nil
}

func (l *Loader) ForFile(path string) (*Pack, bool) {
	ext := strings.ToLower(filepath.Ext(path))
	if p, ok := l.ext[ext]; ok {
		return p, true
	}
	return nil, false
}

func (l *Loader) Get(name string) (*Pack, bool) {
	p, ok := l.packs[name]
	return p, ok
}

func (l *Loader) All() []*Pack {
	out := make([]*Pack, 0, len(l.packs))
	for _, p := range l.packs {
		out = append(out, p)
	}
	return out
}

func (l *Loader) ValidateAll() map[string][]string {
	return ValidateAll(l)
}

func (l *Loader) ReadQuery(p *Pack, queryFile string) ([]byte, error) {
	if p.Dir != "" && !strings.HasPrefix(p.Dir, "embedded:") {
		return os.ReadFile(filepath.Join(p.Dir, queryFile))
	}
	rel := strings.TrimPrefix(p.Dir, "embedded:")
	path := filepath.ToSlash(filepath.Join(rel, queryFile))
	return packsdata.FS.ReadFile(path)
}
