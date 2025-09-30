package main

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"golang.org/x/sync/errgroup"
)

func monitorGoroutines(prevGoroutines int) {
	for {
		time.Sleep(300 * time.Millisecond)
		currentGoroutines := runtime.NumGoroutine()
		change := currentGoroutines - prevGoroutines
		threshold := int(float64(prevGoroutines) * 0.2)

		if change >= threshold {
			fmt.Println("! Предупреждение: Количество горутин увеличилось более чем на 20%!")
		} else if change <= -threshold {
			fmt.Printf("! Предупреждение: Количество горутин уменьшилось более чем на 20%! Текущее количество горутин: %d\n", currentGoroutines)
		}
		fmt.Printf("Текущее количество горутин: %d\n", currentGoroutines)
		prevGoroutines = currentGoroutines
	}
}

func main() {
	g, _ := errgroup.WithContext(context.Background())

	// Мониторинг горутин
	go func() {
		monitorGoroutines(runtime.NumGoroutine())
	}()

	// Имитация активной работы приложения с созданием горутин
	for i := 0; i < 64; i++ {
		g.Go(func() error {
			time.Sleep(5 * time.Second)
			return nil
		})
		time.Sleep(80 * time.Millisecond)
	}

	// Ожидание завершения всех горутин
	if err := g.Wait(); err != nil {
		fmt.Println("Ошибка:", err)
	}
}
