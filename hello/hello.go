package main

import (
	"fmt"
	"example.com/greetings"
    "log"
)


func main() {
    log.SetPrefix("Greeting: ")
    log.SetFlags(0)

    names:=[]string {"Sarwar", "Saikat", "Hasib", "Monaem", "Tanvir"}
    // message, err := greetings.Hello("Sarwar")
    messages, err := greetings.Hellos(names)
    if err != nil {
        log.Fatal(err)
    }
    for name, message := range messages {
        fmt.Printf("%s: %s\n", name, message)
    }
    // fmt.Println(messages)
}