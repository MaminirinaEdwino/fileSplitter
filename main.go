package main

import (
	"fmt"

	"github.com.MaminirinaEdwino/filesplitter/cmd"
)

func main() {
	fmt.Println(`
  _____   _   _            ____            _   _   _     _
 |  ___| (_) | |   ___    / ___|   _ __   | | (_) | |_  | |_    ___   _ __
 | |_    | | | |  / _ \   \___ \  | '_ \  | | | | | __| | __|  / _ \ | '__|
 |  _|   | | | | |  __/    ___) | | |_) | | | | | | |_  | |_  |  __/ | |
 |_|     |_| |_|  \___|   |____/  | .__/  |_| |_|  \__|  \__|  \___| |_|
                                  |_|
`)

	filename := "texte.txt"
	cmd.SplitFile(filename, 105)
}