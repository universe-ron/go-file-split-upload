# Go File Split & Upload

這是一個示範專案，使用 Go 語言將大檔案切分成多個片段，並透過 `0g-storage-client` 上傳、下載及合併。

## 功能

1. **split10.go**：將檔案切成 10 片，大小自動計算  
2. **upload10.go**：使用 `0g-storage-client` 上傳每片  
3. **download_merge10.go**：下載切片並合併成原始檔案  

## 使用方法

1. **切分檔案**  

```bash
go run split10.go
