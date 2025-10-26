package main

import (
    "fmt"
    "sync"
    "time"
)

func main() {
    var mu sync.Mutex
    
    // Горутина 1: захватывает мьютекс надолго
    go func() {
        mu.Lock()
        fmt.Println("Goroutine 1: Lock acquired")
        time.Sleep(2 * time.Second)
        mu.Unlock()
        fmt.Println("Goroutine 1: Lock released")
    }()
    
    time.Sleep(100 * time.Millisecond) // Даем время первой горутине захватить мьютекс
    
    // Горутина 2: пытается захватить мьютекс без блокировки
    go func() {
        // В стандартной библиотеке нет TryLock, но можно эмулировать
        // с помощью select и каналов
        acquired := false
        
        select {
        case <-func() chan struct{} {
            ch := make(chan struct{})
            go func() {
                mu.Lock()
                close(ch)
                // Держим мьютекс 1 секунду
                time.Sleep(1 * time.Second)
                mu.Unlock()
            }()
            return ch
        }():
            acquired = true
        case <-time.After(100 * time.Millisecond):
            acquired = false
        }
        
        if acquired {
            fmt.Println("Goroutine 2: Lock acquired immediately")
        } else {
            fmt.Println("Goroutine 2: Could not acquire lock, doing something else")
        }
    }()
    
    time.Sleep(3 * time.Second)
}