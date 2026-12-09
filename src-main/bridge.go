package main

import "fmt"

type Bridge struct{}

func NewBridge() *Bridge {
	return &Bridge{}
}

func (*Bridge) Hello(name string) any {
	return fmt.Sprintf("你好，%s", name)
}
