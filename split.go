package main

import (
	"fmt"
	"io"
	"os"
)

const NumParts = 10 // 固定切成 10 片

func main() {
	inputFile := "input.bin"

	file, err := os.Open(inputFile)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// 取得檔案大小
	info, err := file.Stat()
	if err != nil {
		panic(err)
	}
	fileSize := info.Size()

	// 每片大小 = 總大小 / 10
	chunkSize := fileSize / NumParts
	fmt.Printf("檔案大小: %d bytes, 每片大小: %d bytes\n", fileSize, chunkSize)

	buffer := make([]byte, chunkSize)

	for i := 0; i < NumParts; i++ {
		n, err := io.ReadFull(file, buffer)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			panic(err)
		}

		partName := fmt.Sprintf("part_%d.bin", i)
		out, err := os.Create(partName)
		if err != nil {
			panic(err)
		}

		_, err = out.Write(buffer[:n])
		out.Close()
		if err != nil {
			panic(err)
		}

		fmt.Println("產生切片:", partName)
	}

	fmt.Println("檔案切割完成，共 10 片！")
}
