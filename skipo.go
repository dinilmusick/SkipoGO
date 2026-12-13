package skipogo

import (
	floksgo "github.com/dinilmusick/FloksGO"
	frnlgo "github.com/dinilmusick/FrnlGO"
	kloksgo "github.com/dinilmusick/KloksGO"
	krnlgo "github.com/dinilmusick/KrnlGO"
)

// Application represents a composed ULTRST-Armada Go application.
type Application struct {
	Name         string
	Kernel       *krnlgo.KernelRegistry
	Store        *frnlgo.StateStore
	Capabilities *kloksgo.CapabilityRegistry
	Components   *floksgo.ComponentRegistry
}

// Compose builds a SkipoGo application wiring all ULTRST-Armada Go layers.
func Compose(name string) *Application {
	kernel := krnlgo.NewKernelRegistry()
	store := frnlgo.NewStateStore()
	return &Application{
		Name:         name,
		Kernel:       kernel,
		Store:        store,
		Capabilities: kloksgo.NewCapabilityRegistry(kernel),
		Components:   floksgo.NewComponentRegistry(store),
	}
}
