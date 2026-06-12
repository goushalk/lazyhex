package editor

import ()

type Cursor struct {
	Offset int
}

// move left method, byte wise {FF} - 1 byte

func (c *Cursor) MoveLeft() {

}

// move right method

func (c *Cursor) MoveRight(max int) {

}

// move up method, Offset wise -16

func (c *Cursor) MoveUp() {

}

// move down method

func (c *Cursor) MoveDown(max int) {

}
