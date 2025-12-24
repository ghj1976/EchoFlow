package larkasync

import (
	"echoflow/larkasync/lark"
	"sync"
)

type ChannelQueue struct {
	messages chan lark.Message
	wg       sync.WaitGroup
}

func NewChannelQueue(bufferSize int) *ChannelQueue {
	return &ChannelQueue{
		messages: make(chan lark.Message, bufferSize),
	}
}

func (cq *ChannelQueue) AddMessage(msg lark.Message) {
	cq.messages <- msg
}

func (cq *ChannelQueue) GetMessage() lark.Message {
	return <-cq.messages
}

func (cq *ChannelQueue) Close() {
	close(cq.messages)
	cq.wg.Wait()
}

func (cq *ChannelQueue) WaitGroup() *sync.WaitGroup {
	return &cq.wg
}
