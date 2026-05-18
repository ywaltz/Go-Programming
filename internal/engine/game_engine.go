package engine

import "go-pokemon-rpg/internal/domain"

type GameEngine struct {
	CurrentState GameState
	Player       *domain.Player
	Pokedex      []domain.Pokemon
	IsRunning    bool
}

func NewGameEngine(player *domain.Player, pokedex []domain.Pokemon) *GameEngine {
	return &GameEngine{
		Player:    player,
		Pokedex:   pokedex,
		IsRunning: true,
	}
}

func (e *GameEngine) ChangeState(state GameState) {
	e.CurrentState = state
}

func (e *GameEngine) Update(input string) {
	if e.CurrentState != nil {
		e.CurrentState.HandleInput(e, input)
	}
}

func (e *GameEngine) Render() {
	if e.CurrentState != nil {
		e.CurrentState.Render()
	}
}