package domain

type Player struct {
	Name  string
	Party []*Pokemon
	Items map[string]int
	Money int
}
