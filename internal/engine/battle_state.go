package engine

import (
	"fmt"
	"math/rand"

	"go-pokemon-rpg/internal/battle"
	"go-pokemon-rpg/internal/domain"
)

type BattleState struct {
	Enemy *domain.Pokemon
}

func (s *BattleState) HandleInput(e *GameEngine, input string) {
	if len(e.Player.Party) == 0 || e.Player.Party[0].HP <= 0 {
		fmt.Println("\n싸울 수 있는 포켓몬이 없다! 눈앞이 깜깜해졌다...")
		e.ChangeState(&MenuState{})
		return
	}

	myPokemon := e.Player.Party[0]

	switch input {
	case "1":
		eff := battle.GetEffectiveness(myPokemon.Type, s.Enemy.Type)
		baseDamage := float64(myPokemon.Attack + rand.Intn(5))
		damage := int(baseDamage * eff)

		s.Enemy.HP -= damage
		fmt.Printf("\n%s의 %s타입 공격! %s에게 %d의 데미지!\n", myPokemon.Name, myPokemon.Type, s.Enemy.Name, damage)

		if eff > 1.0 {
			fmt.Println("효과가 굉장했다!!")
		} else if eff < 1.0 {
			fmt.Println("효과가 별로인 것 같다...")
		}

		// 적을 쓰러뜨렸을 때: 레벨업 로직 추가
		if s.Enemy.HP <= 0 {
			fmt.Printf("\n%s(이)가 쓰러졌다! 전투 승리.\n", s.Enemy.Name)
			
			// 경험치 획득 (적 레벨 * 15)
			gainedExp := s.Enemy.Level * 15
			myPokemon.Exp += gainedExp
			fmt.Printf("%s(은)는 %d의 경험치를 얻었다!\n", myPokemon.Name, gainedExp)

			// 레벨업 체크 (다음 레벨업 필요 경험치: 현재 레벨 * 20)
			requiredExp := myPokemon.Level * 20
			for myPokemon.Exp >= requiredExp {
				myPokemon.Level++
				myPokemon.Exp -= requiredExp
				
				// 능력치 상승
				myPokemon.MaxHP += 5
				myPokemon.HP = myPokemon.MaxHP // 레벨업 시 풀피 회복
				myPokemon.Attack += 2
				
				fmt.Printf("빠밤! %s의 레벨이 %d(으)로 올랐다!\n", myPokemon.Name, myPokemon.Level)
				fmt.Printf("(최대 HP +5, 공격력 +2 증가)\n")
				
				requiredExp = myPokemon.Level * 20 // 다음 레벨업 요구치 갱신
			}

			e.ChangeState(&ExploreState{})
			return
		}

		enemyEff := battle.GetEffectiveness(s.Enemy.Type, myPokemon.Type)
		enemyBaseDamage := float64(s.Enemy.Attack + rand.Intn(5))
		enemyDamage := int(enemyBaseDamage * enemyEff)

		myPokemon.HP -= enemyDamage
		fmt.Printf("%s의 반격! %s(은)는 %d의 데미지를 입었다.\n", s.Enemy.Name, myPokemon.Name, enemyDamage)
		
		if enemyEff > 1.0 {
			fmt.Println("효과가 굉장했다!! (앗, 아프다!)")
		}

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
	fmt.Printf("야생의 %s (Lv.%d | HP: %d/%d) [타입: %s]\n", s.Enemy.Name, s.Enemy.Level, s.Enemy.HP, s.Enemy.MaxHP, s.Enemy.Type)
	fmt.Println("1. 공격하기")
	fmt.Println("2. 몬스터볼 던지기")
	fmt.Println("3. 도망치기")
	fmt.Print("선택: ")
}