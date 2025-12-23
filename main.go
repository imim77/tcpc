package main

import (
	"fmt"
	"log"
	"time"

	"github.com/imim77/tcpc/tcpc"
)

func main() {
	channelLocal, err := tcpc.New[string](":3000", ":4000")
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		time.Sleep(time.Second * 3)
		channelLocal.Sendch <- "GGhhhh"
	}()

	channelRemote, err := tcpc.New[string](":4000", ":3000")
	if err != nil {
		log.Fatal(err)
	}

	time.Sleep(time.Second * 3)
	msg := <-channelRemote.Recvch

	fmt.Println("recieved from the channel over the wire: ", msg)

}
