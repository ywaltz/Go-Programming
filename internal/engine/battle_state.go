package engine

import (
	"fmt"
	"math/rand"

	"go-pokemon-rpg/internal/domain"
)

type BattleState struct {
	Enemy *domain.Pokemon
}

func (s *BattleState) HandleInput(e *GameEngine, input string) {
	// 싸울 수 있는 선두 포켓몬 확인
	if len(e.Player.Party) == 0 || e.Player.Party[0].HP <= 0 {
		fmt.Println("\n싸울 수 있는 포켓몬이 없다! 눈앞이 깜깜해졌다...")
		e.ChangeState(&MenuState{})
		return
	}

	myPokemon := e.Player.Party[0]

	switch input {
	case "1":
		// 내 포켓몬의 공격력 기반 데미지 계산
		damage := myPokemon.Attack + rand.Intn(5)
		s.Enemy.HP -= damage
		fmt.Printf("\n%s의 공격! %s에게 %d의 데미지!\n", myPokemon.Name, s.Enemy.Name, damage)

		if s.Enemy.HP <= 0 {
			fmt.Printf("%s(이)가 쓰러졌다! 전투 승리.\n", s.Enemy.Name)
			e.ChangeState(&ExploreState{})
			return
		}

		// 적의 반격
		enemyDamage := s.Enemy.Attack + rand.Intn(5)
		myPokemon.HP -= enemyDamage
		fmt.Printf("%s의 반격! %s(은)는 %d의 데미지를 입었다.\n", s.Enemy.Name, myPokemon.Name, enemyDamage)

		if myPokemon.HP <= 0 {
			fmt.Printf("\n%s(이)가 쓰러졌다...\n", myPokemon.Name)
		}

	case "2":
		fmt.Println("\n몬스터볼을 던졌다!")
		catchChance := rand.Intn(100)
		bonus := 0
		if s.Enemy.HP <= s.Enemy.MaxHP/2 {
			bonus = 30
		}

		if catchChance+bonus > 50 {
			fmt.Printf("쿠궁... 찰칵! 신난다! %s(을)를 잡았다!\n", s.Enemy.Name)
			e.Player.Party = append(e.Player.Party, s.Enemy)
			e.ChangeState(&ExploreState{})
		} else {
			fmt.Println("아깝다! 몬스터볼에서 탈출했다.")
			enemyDamage := s.Enemy.Attack + rand.Intn(5)
			myPokemon.HP -= enemyDamage
			fmt.Printf("%s의 반격! %d의 데미지를 입었다.\n", s.Enemy.Name, enemyDamage)
		}

	case "3":
		fmt.Println("\n무사히 도망쳤다!")
		e.ChangeState(&ExploreState{})
	default:
		fmt.Println("잘못된 입력입니다.")
	}
}

func (s *BattleState) Render() {
	if s.Enemy == nil {
		return
	}

	fmt.Printf("\n=== 전투 발생! ===\n")
	fmt.Printf("야생의 %s (HP: %d/%d)\n", s.Enemy.Name, s.Enemy.HP, s.Enemy.MaxHP)
	fmt.Println("1. 공격하기")
	fmt.Println("2. 몬스터볼 던지기")
	fmt.Println("3. 도망치기")
	fmt.Print("선택: ")
}