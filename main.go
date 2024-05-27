package main

import (
	"flag"
	"fmt"
	"log"
)

func main() {
	syncCmd := flag.NewFlagSet("sync", flag.ExitOnError)
	dryRun := syncCmd.Bool("dry-run", false, "dry run mode")
	source := syncCmd.String("source", "", "source directory")
	target := syncCmd.String("target", "", "target directory")

	if len(os.Args) < 2 {
		log.Fatal("expected subcommand")
	}

	switch os.Args[1] {
	case "sync":
		syncCmd.Parse(os.Args[2:])
		if *source == "" || *target == "" {
			log.Fatal("source and target directories are required")
		}
		if *dryRun {
			fmt.Println("Dry run mode enabled")
		}
		fmt.Printf("Syncing %s to %s\n", *source, *target)
	default:
		log.Fatal("unknown subcommand")
	}
}