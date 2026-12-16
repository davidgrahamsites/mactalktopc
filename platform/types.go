package platform

type Display struct {
	ID         string
	X, Y, W, H int
	Primary    bool
	Scale      int
}
type Event struct {
	Kind                      string
	X, Y, DX, DY, Button, Key int
	Down                      bool
}
