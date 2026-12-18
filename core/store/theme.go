package store

import "github.com/newoxanamerym/GoVex/pkg/flow"

// ThemeState holds the per-session color theme preference.
type ThemeState struct {
	Dark bool
}

// ThemeActions exposes reactive theme mutations.
type ThemeActions struct {
	Toggle  func()
	SetDark func(dark bool)
}

// Theme is a per-session GoVex flow store for dark/light mode (default: light).
var Theme = flow.DefineWithActions("theme", ThemeState{Dark: false},
	func(ctrl flow.Controller[ThemeState]) ThemeActions {
		return ThemeActions{
			Toggle: func() {
				ctrl.Mutate(func(s *ThemeState) {
					s.Dark = !s.Dark
				})
			},
			SetDark: func(dark bool) {
				ctrl.Mutate(func(s *ThemeState) {
					s.Dark = dark
				})
			},
		}
	})
