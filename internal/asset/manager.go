package asset

import (
	"fmt"
	"image"
	"sync"

	"github.com/fogleman/gg"
)


type Manager struct {
	fontChache map[string]string
	imageCache map[string]image.Image
	mu		   sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		fontChache: make(map[string]string),
		imageCache: make(map[string]image.Image),
	}
}

func (m *Manager) LoadImage(path string) (image.Image, error) {
	m.mu.RLock()
	if img, exists := m.imageCache[path]; exists {
		m.mu.RUnlock()
		return img, nil
	}
	m.mu.RUnlock()

	img, err := gg.LoadImage(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load image: %w", err)
	}

	m.mu.Lock()
	m.imageCache[path] = img
	m.mu.Unlock()

	return img, nil
}