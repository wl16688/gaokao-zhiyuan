package main

import (
	"flag"
	"fmt"
	"log"

	"gaokao-zhiyuan/internal/config"
	"gaokao-zhiyuan/internal/db"
	"gaokao-zhiyuan/internal/scraper"
)

func main() {
	var autoImport bool
	var maxLinks int

	flag.BoolVar(&autoImport, "autoImport", false, "auto import admission_record for csv/xlsx")
	flag.IntVar(&maxLinks, "maxLinks", 50, "max links per seed (0=unlimited)")
	flag.Parse()

	cfg := config.Load()
	gdb, err := db.ConnectMySQL(cfg)
	if err != nil {
		log.Fatalf("db connect failed: %v", err)
	}

	s := scraper.New(gdb)
	rep, err := s.ScrapeAllSeeds(scraper.ScrapeOptions{
		AutoImport: autoImport,
		MaxLinks:   maxLinks,
	})
	if err != nil {
		log.Fatalf("scrape failed: %v", err)
	}

	fmt.Printf("seeds=%d discovered=%d downloaded=%d registered=%d dup=%d imported=%d errors=%d\n",
		rep.Seeds, rep.Discovered, rep.Downloaded, rep.Registered, rep.DuplicatedHash, rep.Imported, len(rep.Errors))
	for _, e := range rep.Errors {
		fmt.Printf(" - %s\n", e)
	}
}
