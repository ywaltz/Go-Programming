package domain

type Pokemon struct {
	ID             int
	Name           string
	Type           string
	HP             int
	MaxHP          int
	Attack         int
	Defense        int
	Speed          int
	Level          int
	Exp            int
	EvolutionLevel int // 진화하는 레벨 (0이면 더 이상 진화 안 함)
	EvolutionID    int // 진화할 포켓몬의 도감 ID
}