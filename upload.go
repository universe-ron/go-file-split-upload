package main

import (
	"fmt"
	"os"
	"os/exec"
)

func uploadPart(part string, fragmentSize string) error {
	cmd := exec.Command(
		"0g-storage-client",
		"upload",
		"--file", part,
		"--fragment-size", fragmentSize,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("開始上傳:", part)
	return cmd.Run()
}

func main() {
	const NumParts = 10
	const FragmentSize = "409.6MB" // 對應每片大小

	for i := 0; i < NumParts; i++ {
		part := fmt.Sprintf("part_%d.bin", i)
		if err := uploadPart(part, FragmentSize); err != nil {
			panic(err)
		}
	}

	fmt.Println("全部上傳完成！")
}
