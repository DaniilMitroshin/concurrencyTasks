package main

import (
	"fmt"
	"time"
)

/*
1. Как будет работать код?
2. Как сделать так, чтобы выводился только первый ch?

func main() {
        ch := make(chan bool)
        ch2 := make(chan bool)
        ch3 := make(chan bool)
        go func() {
                ch <- true
        }()
        go func() {
                ch2 <- true
        }()
        go func() {
                ch3 <- true
        }()

        select {//из пришедших значений выбирается одно, рандомно
        case <-ch:
                fmt.Printf("val from ch")
        case <-ch2:
                fmt.Printf("val from ch2")
        case <-ch3:
                fmt.Printf("val from ch3")
        }
}

//если я правильно понял задание, то ch должен быть приоритетнее, это я бы сделал так:
//вложенный селект после дефолта (или после time.After)
*/

func Task5() {
	ch := make(chan bool)
	ch2 := make(chan bool)
	ch3 := make(chan bool)
	go func() {
		ch <- true
	}()
	go func() {
		ch2 <- true
	}()
	go func() {
		ch3 <- true
	}()

	select {
	case <-ch:
		fmt.Printf("val from ch")
	case <-time.After(time.Second * 1): // - вместо дефолта можно сделать так (тесты показали, что лучше так)
		//default: //если значение из ch не пришло, то смотрим оттуда
		select {
		case <-ch2:
			fmt.Printf("val from ch2")
		case <-ch3:
			fmt.Printf("val from ch3")
		}

	}
}
