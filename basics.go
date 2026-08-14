package main

import (
	"fmt"
	"os"
	"flag"
)

func main() {
    fmt.Println("CLI Currency Converter")

    var arg string = "Test"
    fmt.Println("\n"+arg)

    newArg := "me"
    fmt.Println(newArg)

    fruits := []string{"apple", "mango"}
    fmt.Println(fruits)
    fmt.Println(fruits[0])
    fmt.Println(fruits[1])

    for index, value := range fruits{
    fmt.Printf("\nFruit present at index %d is %s", index, value)
    }

    if(len(os.Args) < 2){
    fmt.Println("\nGo away! Get all details together first.")
    return
    }

    arg1 := os.Args[0]
    arg2 := os.Args[1]
    arg3 := os.Args[2]
    fmt.Println()
    fmt.Println(arg1)
    fmt.Println(arg2)
    fmt.Println(arg3)

    name := flag.String("name", "Hero", "Naam bta na!")
    flag.Parse()
    fmt.Printf("\n Kya baat hai %s, hero lag raha hai aaj", *name)
}
