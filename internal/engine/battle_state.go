package engine

import (
	"fmt"
	"math/rand"

	"go-pokemon-rpg/internal/battle"
	"go-pokemon-rpg/internal/domain"
)

type BattleState struct {
	Enemy        *domain.Pokemon
	Player       *domain.Player
	IsSkillMenu  bool
	IsSwitchMenu bool
	IsItemMenu   bool
}

func (s *BattleState) HandleInput(e *GameEngine, input string) {
	if len(s.Player.Party) == 0 || s.Player.Party[0].HP <= 0 {
		fmt.Println("\n시스템: 싸울 수 있는 포켓몬이 없습니다. 안전한 곳으로 이동합니다.")
		e.ChangeState(&MenuState{})
		return
	}

	myPokemon := s.Player.Party[0]

	if s.IsItemMenu {
		switch input {
		case "1":
			if s.Player.Items["몬스터볼"] <= 0 {
				fmt.Println("시스템: 몬스터볼이 부족합니다.")
				return
			}
			s.Player.Items["몬스터볼"]--
			
			fmt.Printf("\n시스템: 몬스터볼을 던졌다! (남은 몬스터볼: %d개)\n", s.Player.Items["몬스터볼"])
			catchChance := rand.Intn(100)
			bonus := 0
			if s.Enemy.HP <= s.Enemy.MaxHP/2 {
				bonus = 30
			}

			if catchChance+bonus > 50 {
				fmt.Printf("시스템: 포획 성공! %s(을)를 파티에 추가합니다.\n", s.Enemy.Name)
				s.Player.Party = append(s.Player.Party, s.Enemy)
				e.ChangeState(&ExploreState{})
				return
			} else {
				fmt.Println("시스템: 포획 실패. 야생 포켓몬이 몬스터볼에서 빠져나왔습니다.")
			}
			s.IsItemMenu = false

		case "2":
			if s.Player.Items["상처약"] <= 0 {
				fmt.Println("시스템: 상처약이 부족합니다.")
				return
			}
			s.Player.Items["상처약"]--
			
			healAmount := 20
			myPokemon.HP += healAmount
			if myPokemon.HP > myPokemon.MaxHP {
				myPokemon.HP = myPokemon.MaxHP
			}
			fmt.Printf("\n시스템: 상처약을 사용했다! %s의 체력이 회복되었다. (남은 상처약: %d개)\n", myPokemon.Name, s.Player.Items["상처약"])
			s.IsItemMenu = false

		case "3":
			s.IsItemMenu = false
			return
		default:
			fmt.Println("시스템: 잘못된 입력입니다.")
			return
		}

		if !s.IsItemMenu {
			enemyDamage := s.Enemy.Attack + rand.Intn(5)
			myPokemon.HP -= enemyDamage
			fmt.Printf("%s의 공격! %s(은)는 %d의 데미지를 입었다.\n", s.Enemy.Name, myPokemon.Name, enemyDamage)

			if myPokemon.HP <= 0 {
				fmt.Printf("\n%s(이)가 쓰러졌다...\n", myPokemon.Name)
			}
		}
		return
	}

	if s.IsSwitchMenu {
		backButton := fmt.Sprintf("%d", len(s.Player.Party)+1)
		
		if input == backButton {
			s.IsSwitchMenu = false
			return
		}

		selectedIndex := -1
		switch input {
		case "1": selectedIndex = 0
		case "2": selectedIndex = 1
		case "3": selectedIndex = 2
		case "4": selectedIndex = 3
		case "5": selectedIndex = 4
		case "6": selectedIndex = 5
		}

		if selectedIndex >= 0 && selectedIndex < len(s.Player.Party) {
			if selectedIndex == 0 {
				fmt.Println("시스템: 이미 전투에 나와있는 포켓몬입니다.")
				return
			}
			if s.Player.Party[selectedIndex].HP <= 0 {
				fmt.Println("시스템: 체력이 없어 배틀에 내보낼 수 없습니다.")
				return
			}

			s.Player.Party[0], s.Player.Party[selectedIndex] = s.Player.Party[selectedIndex], s.Player.Party[0]
			fmt.Printf("\n시스템: %s(을)를 불러들이고, %s(을)를 내보냅니다!\n", myPokemon.Name, s.Player.Party[0].Name)
			s.IsSwitchMenu = false

			enemyDamage := s.Enemy.Attack + rand.Intn(5)
			s.Player.Party[0].HP -= enemyDamage
			fmt.Printf("\n%s의 공격! %s(은)는 %d의 데미지를 입었다.\n", s.Enemy.Name, s.Player.Party[0].Name, enemyDamage)

			if s.Player.Party[0].HP <= 0 {
				fmt.Printf("\n%s(이)가 쓰러졌다...\n", s.Player.Party[0].Name)
			}
			return
		} else {
			fmt.Println("시스템: 잘못된 입력입니다.")
			return
		}
	}

	skill1 := "몸통박치기"
	skill2 := ""
	switch myPokemon.Type {
	case "불":
		skill2 = "화염방사"
	case "물":
		skill2 = "물대포"
	case "풀":
		skill2 = "덩굴채찍"
	case "전기":
		skill2 = "전기충격"
	default:
		skill2 = "파괴광선"
	}

	if s.IsSkillMenu {
		switch input {
		case "1", "2":
			skillName := skill1
			skillType := "노말"
			if input == "2" {
				skillName = skill2
				skillType = myPokemon.Type
			}

			eff := battle.GetEffectiveness(skillType, s.Enemy.Type)
			baseDamage := float64(myPokemon.Attack + rand.Intn(5))
			if skillType == myPokemon.Type {
				baseDamage *= 1.5
			}
			damage := int(baseDamage * eff)

			s.Enemy.HP -= damage
			fmt.Printf("\n%s의 %s! %s에게 %d의 데미지!\n", myPokemon.Name, skillName, s.Enemy.Name, damage)

			if eff > 1.0 {
				fmt.Println("시스템: 효과가 굉장했다!!")
			} else if eff < 1.0 {
				fmt.Println("시스템: 효과가 별로인 것 같다...")
			}

			if s.Enemy.HP <= 0 {
				fmt.Printf("\n%s(이)가 쓰러졌다! 전투 승리.\n", s.Enemy.Name)
				
				gainedMoney := s.Enemy.Level * 50
				s.Player.Money += gainedMoney
				fmt.Printf("시스템: 전투 보상으로 %d원을 얻었다!\n", gainedMoney)

				gainedExp := s.Enemy.Level * 15
				myPokemon.Exp += gainedExp
				fmt.Printf("시스템: %s(은)는 %d의 경험치를 얻었다!\n", myPokemon.Name, gainedExp)

				requiredExp := myPokemon.Level * 20
				for myPokemon.Exp >= requiredExp {
					myPokemon.Level++
					myPokemon.Exp -= requiredExp
					myPokemon.MaxHP += 5
					myPokemon.HP = myPokemon.MaxHP
					myPokemon.Attack += 2
					fmt.Printf("시스템: %s의 레벨이 %d(으)로 올랐다! (최대 HP +5, 공격력 +2)\n", myPokemon.Name, myPokemon.Level)
					
					// 진화 처리 로직
					if myPokemon.EvolutionLevel > 0 && myPokemon.Level >= myPokemon.EvolutionLevel {
						for _, evoCandidate := range e.Pokedex {
							if evoCandidate.ID == myPokemon.EvolutionID {
								fmt.Printf("\n===================================\n")
								fmt.Printf("시스템: 어라...? %s의 상태가 이상하다!\n", myPokemon.Name)
								fmt.Printf("시스템: 축하합니다! %s(은)는 %s(으)로 진화했습니다!\n", myPokemon.Name, evoCandidate.Name)
								fmt.Printf("===================================\n\n")

								myPokemon.ID = evoCandidate.ID
								myPokemon.Name = evoCandidate.Name
								myPokemon.Type = evoCandidate.Type
								myPokemon.MaxHP += 15 // 진화 보너스 체력
								myPokemon.HP = myPokemon.MaxHP
								myPokemon.Attack += 10 // 진화 보너스 공격력
								myPokemon.EvolutionLevel = evoCandidate.EvolutionLevel
								myPokemon.EvolutionID = evoCandidate.EvolutionID
								break
							}
						}
					}
					requiredExp = myPokemon.Level * 20
				}
				e.ChangeState(&ExploreState{})
				return
			}

			enemyEff := battle.GetEffectiveness(s.Enemy.Type, myPokemon.Type)
			enemyDamage := int(float64(s.Enemy.Attack+rand.Intn(5)) * enemyEff)
			myPokemon.HP -= enemyDamage
			fmt.Printf("%s의 반격! %s(은)는 %d의 데미지를 입었다.\n", s.Enemy.Name, myPokemon.Name, enemyDamage)

			if enemyEff > 1.0 {
				fmt.Println("시스템: 효과가 굉장했다!! (치명타)")
			}

			if myPokemon.HP <= 0 {
				fmt.Printf("\n%s(이)가 쓰러졌다...\n", myPokemon.Name)
			}

			s.IsSkillMenu = false

		case "3":
			s.IsSkillMenu = false
		default:
			fmt.Println("시스템: 잘못된 입력입니다.")
		}
		return
	}

	switch input {
	case "1":
		s.IsSkillMenu = true
	case "2":
		s.IsItemMenu = true
	case "3":
		s.IsSwitchMenu = true
	case "4":
		fmt.Println("\n시스템: 전투에서 무사히 도망쳤습니다.")
		e.ChangeState(&ExploreState{})
	default:
		fmt.Println("시스템: 잘못된 입력입니다.")
	}
}

func (s *BattleState) Render() {
	if s.Enemy == nil || s.Player == nil || len(s.Player.Party) == 0 {
		return
	}

	myPokemon := s.Player.Party[0]

	fmt.Printf("\n=== 전투 발생! ===\n")
	fmt.Printf("[야생] %s (Lv.%d | HP: %d/%d) [타입: %s]\n", s.Enemy.Name, s.Enemy.Level, s.Enemy.HP, s.Enemy.MaxHP, s.Enemy.Type)
	fmt.Println("       VS")
	fmt.Printf("[나의] %s (Lv.%d | HP: %d/%d) [타입: %s]\n", myPokemon.Name, myPokemon.Level, myPokemon.HP, myPokemon.MaxHP, myPokemon.Type)
	fmt.Println("-------------------------")

	if s.IsItemMenu {
		fmt.Println("[가방]")
		fmt.Printf("1. 몬스터볼 (보유: %d개)\n", s.Player.Items["몬스터볼"])
		fmt.Printf("2. 상처약 (보유: %d개)\n", s.Player.Items["상처약"])
		fmt.Println("3. 뒤로가기")
	} else if s.IsSwitchMenu {
		fmt.Println("[교체할 포켓몬을 선택하세요]")
		for i, p := range s.Player.Party {
			status := ""
			if i == 0 {
				status = " (전투 중)"
			} else if p.HP <= 0 {
				status = " (기절)"
			}
			fmt.Printf("%d. %s (Lv.%d | HP: %d/%d)%s\n", i+1, p.Name, p.Level, p.HP, p.MaxHP, status)
		}
		fmt.Printf("%d. 뒤로가기\n", len(s.Player.Party)+1)
	} else if s.IsSkillMenu {
		skill2 := ""
		switch myPokemon.Type {
		case "불":
			skill2 = "화염방사"
		case "물":
			skill2 = "물대포"
		case "풀":
			skill2 = "덩굴채찍"
		case "전기":
			skill2 = "전기충격"
		default:
			skill2 = "파괴광선"
		}
		fmt.Println("1. 몸통박치기")
		fmt.Printf("2. %s\n", skill2)
		fmt.Println("3. 뒤로가기")
	} else {
		fmt.Println("1. 싸운다")
		fmt.Println("2. 가방 (아이템)")
		fmt.Println("3. 포켓몬 (교체)")
		fmt.Println("4. 도망친다")
	}
	fmt.Print("선택: ")
}