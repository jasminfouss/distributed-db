package main

import (
    "fmt"
    "log"

    "github.com/jasminfouss/distributed-db/store"
)

var databaseName string = "DistributedDB"

func main() {
    fmt.Println("Hello, distributed database!")
    fmt.Println("Database name:", databaseName)

    db, err := store.Open("database.log")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    fmt.Println("Database opened successfully!")
}