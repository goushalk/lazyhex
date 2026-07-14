package editor

import ()

type Cursor struct {
	Offset int
}

// move left method, byte wise {FF} - 1 byte

var (
	base int
)

func (c *Cursor) MoveLeft() {

	if c.Offset > 0 {
		c.Offset -= 1
	}
}

// move right method

func (c *Cursor) MoveRight(max int) {

	if c.Offset < max {
		c.Offset += 1
	}
}

// move up method, Offset wise -16

func (c *Cursor) MoveUp() {

	if c.Offset < 16 {
		c.Offset = 0
	} else {
		c.Offset -= 16
	}
}

// move down method

func (c *Cursor) MoveDown(max int) {
	if c.Offset+16 <= max {
		c.Offset += 16
	}
}
