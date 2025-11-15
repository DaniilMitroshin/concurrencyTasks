package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

//1. Merge n channels
//2. Если один из входных каналов закрывается, то нужно закрыть все остальные каналы

//+ протестировать правильность

// func case3(channels ...chan int) chan int {
func Task10(channels ...chan int) chan int {
	resCh := make(chan int)
	wg := sync.WaitGroup{}
	ctx, cancel := context.WithCancel(context.Background())

	for _, ch := range channels {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					//close(ch) - закрывает отправитель
					return
				case v, ok := <-ch:
					//тут еще вроде пишут второй селект, но я не помню зачем
					if !ok {
						cancel()
						return
					}
					//прочатджипитишил и вспомнил
					select {
					case resCh <- v:
					case <-ctx.Done():
						return
					}

				}

			}

		}()
	}

	go func() {
		wg.Wait()
		close(resCh)
		cancel() //надо ли? иначе пишет, что контекст может утечь
	}()

	return resCh

}

func TestTask10() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	channels := []chan int{ch1, ch2, ch3}

	fillCh := func(ch chan int, num int) {
		for i := 0; i < 5; i++ {
			ch <- i
			fmt.Printf("move %d to channel %d \n", i, num)
			time.Sleep(time.Duration(num) * time.Second)
		}

	}
	go func() {
		defer close(ch1)
		fillCh(ch1, 1)

	}()
	go fillCh(ch2, 2)
	go fillCh(ch3, 3)

	resch := Task10(channels...)

	for i := range resch {
		fmt.Println("Получено:", i)
	}
	fmt.Print("конец")

}
