package main

import (
	"fmt"
	"sync"
)

/*
Что выведет код? Исправить все проблемы

func main() {
	ch := make(chan int)
	wg := &sync.WaitGroup{}
	wg.Add(3)
	for i := 0; i < 3; i++ {
		//если версия go после 1.21 (вроде), то можно брать переменную из внешнего скоупа и все будет корректно (замыкание)
		go func(v int) {
			defer wg.Done()
			ch <- v * v //тут дедлок, тк мы не читаем значения (читаем после wg wait)
		}(i)
	}
	//так же не закрываем канал, range не закончится (?)
	wg.Wait()
	var sum int
	for v := range ch {
		sum += v
	}
	fmt.Printf("result: %d\n", sum)
}
*/

func Task1() {
	ch := make(chan int)
	wg := &sync.WaitGroup{}
	wg.Add(3) //лучше wg.Add(1) на каждой итерации, но в целом без разницы
	for i := 0; i < 3; i++ {
		go func(v int) {
			defer wg.Done()
			ch <- v * v
		}(i)
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	var sum int
	for v := range ch {
		sum += v
	}
	fmt.Printf("result: %d\n", sum)
}
