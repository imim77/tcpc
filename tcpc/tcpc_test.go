package tcpc

import (
	"fmt"
	"testing"
)

func TestNewReciver(t *testing.T) {

	reciever, err := NewReciever[int](":3000")
	if err != nil {
		t.Error(err)
	}
	sender, err := NewSender[int](":3000")
	if err != nil {
		t.Error(err)
	}
	sender.Chan <- 100

	msg := <-reciever.Chan
	fmt.Println(msg)
}
