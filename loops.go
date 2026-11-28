package main
import "fmt"

func main() {
  fruits := [2]string{"Apple", "Banana"}
  locations := [3]string{"Guntur", "Ongole", "Krishna"}

  for i:=0; i < len(fruits); i++ {
    for j:=0; j < len(locations); j++ {
      fmt.Println(fruits[i], locations[j])
    }
  }
}
