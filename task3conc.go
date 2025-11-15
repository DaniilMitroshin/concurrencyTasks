package main

import (
	"fmt"
	"sync"
	"time"
)

/*
Будет ошибка что все горутины заблокированы. Какие горутины будут заблокированы? И почему?

//в конспектах нашел: **Утечка горутин** - Если никто не читает из канала, отправитель блокируется навсегда.
package main
import "fmt"
func main() {
  ch := make(chan int)
  ch <- 1
  go func() {
    fmt.Println(<-ch)
  }()
}

*/

func Task3() {
	ch := make(chan int)
	wg := &sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()
		ch <- 1
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println(<-ch)
	}()
	wg.Wait()

}

func Task3ver2() {
	ch := make(chan int, 1)
	ch <- 1
	go func() {
		fmt.Println(<-ch)
	}()
	time.Sleep(time.Second * 1)
}
