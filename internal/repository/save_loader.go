package repository

import (
	"encoding/json"
	"os"

	"go-pokemon-rpg/internal/domain"
)

// 세이브 파일 저장
func SaveGame(player *domain.Player, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // JSON 파일 예쁘게 줄바꿈 해주는 옵션
	return encoder.Encode(player)
}

// 세이브 파일 불러오기
func LoadGame(filename string) (*domain.Player, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var player domain.Player
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&player); err != nil {
		return nil, err
	}
	return &player, nil
}