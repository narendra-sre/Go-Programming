package main
import "fmt"

func main() {
  number := 5
  switch number {
    case 1,3,5,7:
	    fmt.Println("Odd Number")
    case 2,4,6,8:
	    fmt.Println("Even Number")
    default:
	    fmt.Println("Neither Even Nor Odd")
  }
}
