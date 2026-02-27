package state

import "github.com/dbd/ShellQuest/internal/domain/types"

// ClassProgress tracks a character's progress in a specific class
type ClassProgress struct {
	Class types.ClassKey
	Level int
}
