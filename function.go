package main
import "fmt"

func myMessage() {
  fmt.Println("I just got executed!")
}

func familyName(fname string) {
  fmt.Println("Hello", fname, "Sivangula")
}

// Specifying Return type
func addition(x int, y int) int {
  return x + y
}

// Specifying What variable to return and its type
func subtraction(x int, y int) (result int) {
  result = x - y
  return
}

// Multiple Return Values
func ageName(age int, Name string) (newAge int, newName string) {
  newAge++
  newName = Name + "Sivangula"
  return
}

func main() {
  myMessage()
  familyName("Narendra")
  familyName("RamaKrishna")
  familyName("AppaRao")
  familyName("Suguna")
  return_value := addition(10, 9)
  fmt.Println(return_value)
  sub_return_value := subtraction(10, 9)
  fmt.Println(sub_return_value)
  age, Name := ageName(24, "Narendra")
  fmt.Printf("Age: %v\tName: %v\n", age, Name)

  // Omiting the Non required return value
  _, name := ageName(25, "Ram")
  fmt.Printf("Name: %v\n", name)
}
