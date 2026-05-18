package engine

type GameState interface {
	HandleInput(engine *GameEngine, input string)
	Render()
}
