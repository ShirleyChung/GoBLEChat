# Go BLE Chat

以 Go 實作的 BLE 對聊工具，提供 Peripheral 與 Central 兩種角色，透過 GATT 自訂服務 (`0000feed-0000-1000-8000-00805f9b34fb`) 實現文字訊息收發。

## 功能概覽
- Peripheral：廣播名稱 `GoBLEChat`、建立 TX/RX Characteristics、接收 RX 寫入並於 console 顯示、將本地輸入以 notify 傳出。
- Central：掃描名稱或 Service UUID，連線後訂閱 TX notify、將本地輸入寫入 RX。
- CLI：同步顯示 SEND/RECV，支援 Ctrl+C 優雅關閉，並對異常斷線重新進入廣播/掃描。

## 專案結構
```
cmd/
  peripheral/
    main.go
  central/
    main.go
internal/
  ble/service.go
  cli/console.go
go.mod
README.md
```

## 需求
- Go 1.21+（或 TinyGo 0.30+）
- `tinygo.org/x/bluetooth`
- **Linux (BlueZ 5.64+)**：完整支援 Peripheral 和 Central 模式（推薦）
- **macOS**：主要支援 Central 模式，Peripheral 模式支援有限
- 權限：Linux 需 `sudo` 或加入 `bluetooth` 群組，並啟用 `bluetoothd --experimental`

## 平台限制說明
- **Linux**：完整支援 Peripheral 和 Central 模式，建議在 Linux 環境下測試完整功能
- **macOS**：
  - `tinygo.org/x/bluetooth` 在 macOS 上主要支援 Central 模式（掃描和連接）
  - Peripheral 模式（advertising 和 service）在 macOS 上**不支援**
  - 程式使用 build tags 自動偵測平台：在 macOS 上執行 `peripheral` 會顯示適當的錯誤訊息
  - 若需要在 macOS 上完整測試 Peripheral 功能，可考慮使用 `github.com/muka/go-bluetooth` 或其他平台特定的 BLE 套件

## 安裝
```bash
go mod tidy
```

## 建置與執行

### Linux（推薦，完整功能）
```bash
# 確保藍牙服務運行並有適當權限
sudo systemctl start bluetooth
# 或將使用者加入 bluetooth 群組
sudo usermod -aG bluetooth $USER

# Peripheral
go run ./cmd/peripheral

# Central（在另一個終端）
go run ./cmd/central
```

### macOS（主要支援 Central 模式）
```bash
# Central（掃描和連接）- 完整支援
go run ./cmd/central

# Peripheral - 會顯示錯誤訊息，說明平台限制
go run ./cmd/peripheral
# 輸出：Peripheral mode is not fully supported on macOS
# 建議使用 Linux 環境測試 Peripheral 功能
```

### TinyGo（選擇性）
```bash
tinygo flash -target=itsybitsy-nrf52840 ./cmd/peripheral
tinygo flash -target=itsybitsy-nrf52840 ./cmd/central
```
> 若平台不支援 `tinygo.org/x/bluetooth`，可改用 `github.com/muka/go-bluetooth`，並在 README 記錄切換方法。

## 操作流程
1. 啟動 Peripheral，確認 console 顯示「Advertising as GoBLEChat」。
2. 啟動 Central，等待掃描找到目標後自動連線。
3. 兩端輸入文字即可互相收發；訊息格式：`[2025-11-19T12:00:00Z][PERIPHERAL][RECV] hello`。

## 錯誤處理與日誌
- 全域 logger：包含 timestamp、角色、方向（SEND/RECV）。
- 斷線後：Peripheral 回到 advertising，Central 重新掃描並嘗試連回。
- Ctrl+C：攔截 `os.Interrupt`，關閉通知/訂閱後退出。

## 測試計畫
1. **基礎連線**：Peripheral 啟動後，Central 於 5 秒內連線並訂閱 TX。
2. **雙向文字**：Central -> Peripheral、Peripheral -> Central 各傳 3 則訊息，確認 console 輸出一致。
3. **斷線重連**：手動關閉 Peripheral，再重新啟動，Central 應重新連線並恢復通知。
4. **權限測試**（Linux）：使用非 root 帳號執行，若失敗需檢查 `bluetooth` 群組或 `sudo setcap 'cap_net_raw,cap_net_admin+eip' $(which go)`。

## 已知問題與限制
- macOS 上的 Peripheral 模式可能無法正常運作，建議在 Linux 環境下測試
- 若遇到編譯錯誤，請確認 `tinygo.org/x/bluetooth` 版本與平台相容性
- Linux 上需要適當的藍牙權限，請參考上述權限設定

## 替代方案
若 `tinygo.org/x/bluetooth` 在您的平台上無法正常運作，可考慮：
1. 使用 `github.com/muka/go-bluetooth`（Linux BlueZ wrapper）
2. 使用平台特定的 BLE 套件
3. 在支援的平台上（如 Linux）進行測試
