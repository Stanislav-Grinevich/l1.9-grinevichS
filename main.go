// L1.9 — Конвейер чисел
package main

import (
	"fmt"
)

func main() {
	// исходные данные
	arr := []int{1, 2, 3, 4, 5}

	nums := make(chan int)
	out := make(chan int)

	//генерация чисел
	go func() {
		for _, v := range arr {
			nums <- v
		}
		close(nums)
	}()

	//обработка
	go func() {
		for x := range nums {
			out <- x * 2
		}
		close(out)
	}()

	//чтение и печать
	for v := range out {
		fmt.Println(v)
	}
}
