package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"go-pokemon-rpg/internal/domain"
	"go-pokemon-rpg/internal/engine"
	"go-pokemon-rpg/internal/repository"
)

func main() {
	pokedex, err := repository.LoadPokemons("data/pokemons.json")
	if err != nil {
		log.Fatalf("도감 데이터를 불러오는데 실패했습니다: %v\n", err)
	}

	reader := bufio.NewReader(os.Stdin)
	var player *domain.Player

	if _, err := os.Stat("data/savefile.json"); err == nil {
		fmt.Print("저장된 리포트가 있습니다. 이어서 하시겠습니까? (y/n): ")
		loadInput, _ := reader.ReadString('\n')
		if strings.TrimSpace(strings.ToLower(loadInput)) == "y" {
			player, err = repository.LoadGame("data/savefile.json")
			if err == nil {
				fmt.Printf("\n데이터를 성공적으로 불러왔습니다. 환영합니다, %s!\n", player.Name)
			} else {
				fmt.Println("\n세이브 파일을 읽는데 실패했습니다. 새 게임을 시작합니다.")
				player = nil
			}
		}
	}

	if player == nil {
		fmt.Println("=======================================")
		fmt.Println("오박사: 포켓몬스터의 세계에 온 것을 환영한다!")
		fmt.Print("오박사: 모험을 떠날 너의 이름은 무엇이냐? (입력): ")
		nameInput, _ := reader.ReadString('\n')
		nameInput = strings.TrimSpace(nameInput)

		if nameInput == "" {
			nameInput = "시리"
		}

		// 아이템 맵 초기화 및 기본 아이템 지급
		player = &domain.Player{
			Name:  nameInput,
			Money: 1000,
			Party: []*domain.Pokemon{},
			Items: map[string]int{
				"몬스터볼": 5,
				"상처약":   3,
			},
		}

		fmt.Printf("\n오박사: 반갑다 %s! 여기 테이블에 포켓몬 3마리가 있다. 하나를 고르거라.\n", player.Name)
		fmt.Println("1. 이상해씨(풀)  2. 파이리(불)  3. 꼬부기(물)")
		fmt.Print("선택: ")
		starterInput, _ := reader.ReadString('\n')
		starterInput = strings.TrimSpace(starterInput)

		var starter domain.Pokemon
		switch starterInput {
		case "2":
			starter = pokedex[1]
		case "3":
			starter = pokedex[2]
		default:
			starter = pokedex[0]
		}

		player.Party = append(player.Party, &starter)
		fmt.Printf("오박사: 오호! %s(을)를 선택했구나. 훌륭한 파트너가 될 거다!\n", starter.Name)
		fmt.Println("=======================================")
	}

	gameEngine := engine.NewGameEngine(player, pokedex)
	gameEngine.ChangeState(&engine.MenuState{})

	for gameEngine.IsRunning {
		gameEngine.Render()
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		gameEngine.Update(input)
	}

	fmt.Println("게임이 종료되었습니다.")
}