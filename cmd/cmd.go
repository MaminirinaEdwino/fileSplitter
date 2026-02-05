package cmd

import (
	"bufio"
	"bytes"
	"fmt"

	// "io"
	"os"
	"strings"
)

func SplitFile(filename string, lineNumber int){
	file, _ := os.Open(filename)
	fileName := strings.Split(filename, ".")
	partFilename := fileName[0]+".part%d"
	if strings.Contains(filename, ".txt") {
		partFilename+=".txt"
	}
	r := bufio.NewReader(file)

	
	partCounter := 1
	for {
		_, err := r.Read(part)
		if err != nil {
			break
		}
		tmpFile, _ := os.Create(fmt.Sprintf(partFilename, partCounter))
		tmpFile.Write(part)
		partCounter++
		
	}
}

func JoinFile(){

}