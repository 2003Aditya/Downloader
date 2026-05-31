package cli

import (
	"os"

	"github.com/2003Aditya/go-downloader/internal/downloader"
)


func CLI() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	link := os.Args[1]

	downloader.Downloader(link)

}
