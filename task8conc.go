package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

/*
1. Что выведется и как исправить?
//гонка данных, результатнепредсказуем
//можно обложить мьютексами, но лучше использовать атомики

func main() {
  var counter int
  for i := 0; i < 1000; i++ {
    go func() {
      counter++//data race
    }()
  }
  fmt.Println(counter)
}
*/

func Task8() {
	counter := atomic.Int64{}
	wg := &sync.WaitGroup{}
	wg.Add(1000)
	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()
			counter.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println(counter.Load())
}
