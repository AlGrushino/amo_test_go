package main

import "fmt"

// PrintSorted принимает на вход два канала, каждый из которых возвращает конечную монотонно неубывающую
// последовательность целых чисел (т.е. отсортированные по возрастанию). Необходимо объединить значения
// из обоих каналов и вывести их в stdout в виде одной монотонно неубывающей последовательности.
//
// Пример:
// In: a = [0, 0, 3, 4]; b = [1, 3, 4, 6, 8]
// Out: res = [0, 0, 1, 3, 3, 4, 4, 6, 8]
//
// Для проверки решения запустите тесты: go test -v
func PrintSorted(ch1, ch2 <-chan int) {
	a, ok_a := <-ch1
	b, ok_b := <-ch2

	for ok_a || ok_b {
		if !ok_b || (ok_a && a <= b) {
			fmt.Println(a)
			a, ok_a = <-ch1
		} else {
			fmt.Println(b)
			b, ok_b = <-ch2
		}
	}

}

func main() {
	a := make(chan int)
	b := make(chan int)

	go func() {
		defer close(a)
		a <- 1
		a <- 4
		a <- 6
	}()

	go func() {
		defer close(b)
		b <- 2
		b <- 3
		b <- 5
		b <- 7
		b <- 8
		b <- 9
	}()

	PrintSorted(a, b)
}
