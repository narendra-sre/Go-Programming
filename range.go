package main
import "fmt"

func main() {
  fruits := [3]string{"Narendra", "Kumar", "Sivangula"}
  for index, value := range fruits {
    fmt.Printf("%v\t%v\n", index, value)
  }

// Omit the Index
  for _, value := range fruits {
    fmt.Printf("%v\n", value)
  }

// Omit the values
  for index,_ := range fruits {
    fmt.Printf("%v\n", index)
  }
}
