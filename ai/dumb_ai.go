package ai

import (
	"tank-game/lib/game"
)

type DumbAI struct {
	commands game.Commands
}

func NewDumbAI(commands game.Commands) *DumbAI {
	return &DumbAI{commands: commands}
}

func (a *DumbAI) Initialize(_ game.AIState) {}

func (a *DumbAI) Update(state game.AIState, commands *game.Commands) {
	*commands = a.commands
}
