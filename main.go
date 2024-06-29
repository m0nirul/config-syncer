package main

import (
    "config-syncer/internal/syncer"
    "fmt"
)

func main() {
    syncer := syncer.NewSyncer()
    fmt.Println(syncer)
}
