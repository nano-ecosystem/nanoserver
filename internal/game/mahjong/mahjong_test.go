package mahjong

import (
	"testing"
)

func TestNew(t *testing.T) {
	for i := 0; i < 72; i++ {
		mj := TileFromID(i)
		if mj.Suit != i/36 {
			t.Fail()
		}
		if mj.Rank != i/4%9+1 {
			t.Fail()
		}
	}
}
