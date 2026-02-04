package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func SplitFile(filename string, partSize int){
	file, _ := os.Open(filename)
	fileName := strings.Split(filename, ".")
	partFilename := fileName[0]+".part%d"
	if strings.Contains(filename, ".txt") {
		partFilename+=".txt"
	}
	r := bufio.NewReader(file)

	blockSize := 1024 * 1024 * partSize
	part := make([]byte, blockSize)
	partCounter := 1
	for {
		_, err := r.Read(part)
		if err == io.EOF {
			break
		}
		tmpFile, _ := os.Create(fmt.Sprintf(partFilename, partCounter))
		tmpFile.Write(part)
		partCounter++
	}
}

func JoinFile(){

}