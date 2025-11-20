package main

import (
    "io"
    "os"
    "fmt"
)

func main() {
    out, _ := os.Create("merged_output.bin")
    defer out.Close()

    for i := 0; i < 10; i++ {
        part := fmt.Sprintf("downloaded_%d.bin", i)
        f, _ := os.Open(part)

        io.Copy(out, f)
        f.Close()
        fmt.Println("合併:", part)
    }

    fmt.Println("合併完成！產生 merged_output.bin")
}
