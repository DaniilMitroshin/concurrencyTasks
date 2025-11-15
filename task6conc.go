package main

import (
	"fmt"
	"sync"
)

/*
// data race результат непредсказуем

var globalMap = map[string][]int{"test": make([]int, 0), "test2": make([]int, 0), "test3": make([]int, 0)}
var a = 0 //доступ к глобальной переменной конкурентый, может быть гонка данных ( a=10, в другой a=11, присвоение в первой)
//надо обложить мьютексами (атомики не подойдут, тк изменение переменной и запись в мапу 2 разные операции)

func main() {
    wg := sync.WaitGroup{}
    wg.Add(3)
    go func() {
        wg.Done()
        a=10
        globalMap["test"] = append(globalMap["test"], a)

    }()
    go func() {
        wg.Done()
        a=11
        globalMap["test2"] = append(globalMap["test2"], a)
    }()
    go func() {
        wg.Done()
        a=12
        globalMap["test3"] = append(globalMap["test3"], a)
    }()
    wg.Wait()
    fmt.Printf("%v", globalMap)
    fmt.Printf("%d", a) //значение a все равно будет непредсказуемо, тк не ясно в каком порядке будут выполняться горутинки
	//надо чтобы было предсказуемо?
}

//исправленная версия, добавил мьютексы
// мапа предсказуема, переменная а - нет
*/

var globalMap = map[string][]int{"test": make([]int, 0), "test2": make([]int, 0), "test3": make([]int, 0)}
var a = 0

func Task6() {
	wg := sync.WaitGroup{}
	wg.Add(3)
	mutex := &sync.Mutex{}

	go func() {
		wg.Done()
		mutex.Lock()
		a = 10
		globalMap["test"] = append(globalMap["test"], a)
		mutex.Unlock()

	}()
	go func() {
		wg.Done()
		mutex.Lock()
		a = 11
		globalMap["test2"] = append(globalMap["test2"], a)
		mutex.Unlock()
	}()
	go func() {
		wg.Done()
		mutex.Lock()
		a = 12
		globalMap["test3"] = append(globalMap["test3"], a)
		mutex.Unlock()
	}()
	wg.Wait()
	fmt.Printf("%v", globalMap)
	fmt.Printf("%d", a)
}
