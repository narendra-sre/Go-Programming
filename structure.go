package main
import "fmt"

type Person struct {
  name string
  age int
  job string
  salary int
}

func main() {
  var pers1 Person
  var pers2 Person

  // Person1 Specification
  pers1.name = "Narendra"
  pers1.age = 24
  pers1.job = "DevOps Engineer"
  pers1.salary = 700000

  // Person2 Specification
  pers2.name = "RamaKrishna"
  pers2.age = 27
  pers2.job = "Data Engineer"
  pers2.salary = 1400000

  //Access and Print Person1 Info
  fmt.Println("Name:\t", pers1.name)
  fmt.Println("Age:\t", pers1.age)
  fmt.Println("Job:\t", pers1.job)
  fmt.Println("Salary:\t", pers1.salary)

  // Access and Print Person2 Info
  fmt.Println("\nName:\t", pers2.name)
  fmt.Println("Age:\t", pers2.age)
  fmt.Println("Job:\t", pers2.job)
  fmt.Println("Salary:\t", pers2.salary)
}
