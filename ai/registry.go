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
	RegisterAI("example_2", func() game.AI { return NewExampleAI2() })
	RegisterAI("test_ai_3", func() game.AI { return NewTestAI3() })
	RegisterAI("test_ai_4", func() game.AI { return NewTestAI4() })
	RegisterAI("test_ai_5", func() game.AI { return NewTestAI5() })
	RegisterAI("test_ai_6", func() game.AI { return NewTestAI6() })
	RegisterAI("test_ai_7", func() game.AI { return NewTestAI7() })
	RegisterAI("test_ai_8", func() game.AI { return NewTestAI8() })
	RegisterAI("jasper_ai", func() game.AI { return NewAdvancedAI() })
}
