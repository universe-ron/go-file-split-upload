package main

import (
    "os"
)

func main() {
    // 產生 4GB 測試檔案
    f, _ := os.Create("input.bin")
    f.Truncate(4 * 1024 * 1024 * 1024) // 4GB
    f.Close()
}
