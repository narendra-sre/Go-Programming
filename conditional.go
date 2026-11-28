package main
import "fmt"

func main() {
  time := 100
  if time < 90 {
    fmt.Println("Good Day...")
  } else if time < 150 {
    fmt.Println("Good Evening...")
  } else {
    fmt.Println("Good Night...")
  }
}
