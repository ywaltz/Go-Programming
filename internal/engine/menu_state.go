package engine

import (
	"fmt"
	"go-pokemon-rpg/internal/repository"
)

type MenuState struct{}

func (s *MenuState) HandleInput(e *GameEngine, input string) {
	switch input {
	case "1":
		fmt.Println("\n마을 밖 풀숲으로 나갑니다.")
		e.ChangeState(&ExploreState{})
	case "2":
		fmt.Println("\n=== 내 포켓몬 파티 ===")
		if len(e.Player.Party) == 0 {
			fmt.Println("파티에 포켓몬이 없습니다.")
		} else {
			for i, p := range e.Player.Party {
				requiredExp := p.Level * 20
				fmt.Printf("[%d] %s (Lv.%d | HP: %d/%d | EXP: %d/%d)\n", i+1, p.Name, p.Level, p.HP, p.MaxHP, p.Exp, requiredExp)
			}
		}
		fmt.Println("======================")
	case "3":
		fmt.Println("\n간호순: 포켓몬 센터에 오신 것을 환영합니다.")
		fmt.Println("띠링-띠링-띠링!")
		for _, p := range e.Player.Party {
			p.HP = p.MaxHP
		}
		fmt.Println("간호순: 포켓몬들이 모두 건강해졌습니다!")
	case "4":
		fmt.Println("\n프렌들리숍으로 이동합니다.")
		e.ChangeState(&ShopState{Player: e.Player})
	case "5":
		err := repository.SaveGame(e.Player, "data/savefile.json")
		if err != nil {
			fmt.Println("\n리포트 작성 실패:", err)
		} else {
			fmt.Println("\n리포트를 꼼꼼히 기록했다! (저장 완료)")
		}
	case "6":
		fmt.Println("게임을 종료합니다.")
		e.IsRunning = false
	default:
		fmt.Println("시스템: 잘못된 입력입니다.")
	}
}

func (s *MenuState) Render() {
	fmt.Println("\n=== 마을 메뉴 ===")
	fmt.Println("1. 모험 떠나기")
	fmt.Println("2. 내 포켓몬 파티 확인")
	fmt.Println("3. 포켓몬 센터 (회복)")
	fmt.Println("4. 프렌들리숍 (아이템 구매)")
	fmt.Println("5. 리포트 기록 (저장)")
	fmt.Println("6. 게임 종료")
	fmt.Print("선택: ")
}