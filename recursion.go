package main
import "fmt"

func countTest(x int) int {
  if x == 11 {
    return 0
  }

  fmt.Println(x)
  return countTest(x + 1)
}

func main() {
  countTest(1)
}
