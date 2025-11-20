package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

func downloadPart(cid string, output string, fragmentSize string) error {
	cmd := exec.Command(
		"0g-storage-client",
		"download",
		"--cid", cid,
		"--output", output,
		"--fragment-size", fragmentSize,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Println("下載:", cid)
	return cmd.Run()
}

func mergeParts(parts []string, output string) error {
	out, err := os.Create(output)
	if err != nil {
		return err
	}
	defer out.Close()

	for _, part := range parts {
		f, err := os.Open(part)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, f)
		f.Close()
		if err != nil {
			return err
		}
		fmt.Println("合併:", part)
	}
	return nil
}

func main() {
	const NumParts = 10
	const FragmentSize = "409.6MB"

	// 下載 CID (請替換為實際 CID)
	cids := []string{
		"CID_PART_0",
		"CID_PART_1",
		"CID_PART_2",
		"CID_PART_3",
		"CID_PART_4",
		"CID_PART_5",
		"CID_PART_6",
		"CID_PART_7",
		"CID_PART_8",
		"CID_PART_9",
	}

	parts := make([]string, 0, NumParts)
	for i, cid := range cids {
		part := fmt.Sprintf("downloaded_%d.bin", i)
		if err := downloadPart(cid, part, FragmentSize); err != nil {
			panic(err)
		}
		parts = append(parts, part)
	}

	if err := mergeParts(parts, "merged_output.bin"); err != nil {
		panic(err)
	}

	fmt.Println("檔案合併完成！產生 merged_output.bin")
}
