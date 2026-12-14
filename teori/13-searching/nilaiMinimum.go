package main 
import "fmt"

const nMax int = 1000
type tabInt[nMax]int

func minimum(T tabInt, N int) int {
	idx := 0
	for i := 1; i < N; i++ {
		if T[i] < T[idx] {
			idx = i
		}
	}
	
	return idx
}

func main() {
	var (
		T tabInt
		n int
	)

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}

	min := T[minimum(T, n)]

	fmt.Println(min)
}