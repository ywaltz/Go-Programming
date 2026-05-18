package repository

import (
	"encoding/json"
	"os"
	"go-pokemon-rpg/internal/domain"
)

func LoadPokemons(filename string) ([]domain.Pokemon, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var pokemons []domain.Pokemon
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&pokemons); err != nil {
		return nil, err
	}
	return pokemons, nil
}