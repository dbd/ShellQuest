package sprite

var Characters = CharacterSheet{
	Player: Sprite{X: 0, Y: 0, W: 16, H: 32},
	Enemy:  Sprite{X: 16, Y: 0, W: 16, H: 32},
	Dead:   Sprite{X: 32, Y: 0, W: 16, H: 32},
}
