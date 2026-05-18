package engine

import (
	"fmt"
	"go-pokemon-rpg/internal/domain"
)

type ShopState struct {
	Player *domain.Player
}

func (s *ShopState) HandleInput(e *GameEngine, input string) {
	switch input {
	case "1":
		if s.Player.Money >= 200 {
			s.Player.Money -= 200
			s.Player.Items["몬스터볼"]++
			fmt.Printf("\n시스템: 몬스터볼을 샀다! (남은 돈: %d원)\n", s.Player.Money)
		} else {
			fmt.Println("\n시스템: 돈이 부족합니다.")
		}
	case "2":
		if s.Player.Money >= 300 {
			s.Player.Money -= 300
			s.Player.Items["상처약"]++
			fmt.Printf("\n시스템: 상처약을 샀다! (남은 돈: %d원)\n", s.Player.Money)
		} else {
			fmt.Println("\n시스템: 돈이 부족합니다.")
		}
	case "3":
		fmt.Println("\n마을로 돌아갑니다.")
		e.ChangeState(&MenuState{})
	default:
		fmt.Println("\n시스템: 잘못된 입력입니다.")
	}
}

func (s *ShopState) Render() {
	fmt.Printf("\n=== 프렌들리숍 (소지금: %d원) ===\n", s.Player.Money)
	fmt.Println("점원: 어서오세요! 무엇을 찾으시나요?")
	fmt.Println("1. 몬스터볼 구매 (200원)")
	fmt.Println("2. 상처약 구매 (300원)")
	fmt.Println("3. 나가기")
	fmt.Print("선택: ")
}