package engine

import (
	"fmt"
	"math/rand"
)

type ExploreState struct{}

func (s *ExploreState) HandleInput(e *GameEngine, input string) {
	switch input {
	case "1":
		fmt.Println("\n풀숲을 뒤지는 중...")
		if rand.Intn(100) < 50 {
			randomIndex := rand.Intn(len(e.Pokedex))
			enemyTemplate := e.Pokedex[randomIndex]
			
			enemy := enemyTemplate

			fmt.Printf("앗! 야생의 %s(이)가 튀어나왔다!\n", enemy.Name)
			// 배틀 상태로 넘어갈 때 Player 정보도 같이 넘겨줌!
			e.ChangeState(&BattleState{Enemy: &enemy, Player: e.Player})
		} else {
			fmt.Println("아무 일도 일어나지 않았다.")
		}
	case "2":
		fmt.Println("\n마을로 돌아갑니다.")
		e.ChangeState(&MenuState{})
	default:
		fmt.Println("잘못된 입력입니다.")
	}
}

func (s *ExploreState) Render() {
	fmt.Println("\n=== 필드 탐험 ===")
	fmt.Println("1. 풀숲 탐색하기")
	fmt.Println("2. 마을로 돌아가기")
	fmt.Print("선택: ")
}