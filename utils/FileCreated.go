package utils

import (
	"fmt"
	"os"
)


func CreateFile(FileName string) {

	err := os.Mkdir(FileName, 0755)
	if err != nil {
		fmt.Println("Error Creating Folder", err)
		return
	}

	fmt.Println("File Created Successfully")

}
