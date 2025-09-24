package ai

import (
	"tank-game/lib/game"
)

// Registry holds all registered AI implementations
var Registry = make(map[string]func() game.AI)

// RegisterAI registers an AI constructor function
func RegisterAI(name string, constructor func() game.AI) {
	Registry[name] = constructor
}

// GetAllAIs returns all registered AI constructors
func GetAllAIs() map[string]func() game.AI {
	return Registry
}

// init registers all AI implementations
func init() {
	RegisterAI("example", func() game.AI { return NewExampleAI() })
	RegisterAI("merel_ai", func() game.AI { return NewMerelAI() })
	RegisterAI("jasper_ai", func() game.AI { return NewAdvancedAI() })
	RegisterAI("max_ai", func() game.AI { return NewMaxAI() })
	RegisterAI("bert_ai", func() game.AI { return NewBertAI() })
	RegisterAI("dumb_left_ai", func() game.AI { return NewDumbAI(game.Commands{TurnLeft: true}) })
	RegisterAI("dumb_right_ai", func() game.AI { return NewDumbAI(game.Commands{TurnRight: true}) })
}
