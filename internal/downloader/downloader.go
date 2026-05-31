package downloader

import (
	"fmt"

	"github.com/2003Aditya/go-downloader/utils"
)


func Downloader(url string) {

	fmt.Printf("The url you pasted %s", url)
	fmt.Println()


	StartDownloading(url)

}


func StartDownloading(url string) {

	//first take the response from the url - so we could know what to name the
	//name the downloaded file


	// create a file where to download the url's related file
	var FileName string
	utils.CreateFile(FileName)


	//
}
