package domain

type Pokemon struct {
	ID        int
	Name      string
	Type      string
	HP        int
	MaxHP     int
	Attack    int
	Defense   int
	Speed     int
	Level     int
	Exp       int // 새로 추가된 경험치 변수
}