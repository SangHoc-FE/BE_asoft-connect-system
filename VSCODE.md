# VSCode Configuration Guide

## 🎯 Run and Debug (F5)

VSCode đã được cấu hình với 4 debug configurations:

### 1. **Run Worker** (Default)

- Chạy worker bình thường
- Shortcut: `F5`
- Tương đương: `go run main.go`

### 2. **Test Database Connection**

- Test kết nối database only
- Shortcut: Select từ dropdown rồi `F5`
- Tương đương: `go run main.go --test-db`

### 3. **Debug Worker**

- Chạy ở chế độ debug với log level = debug
- Có thể đặt breakpoint
- Shortcut: Select từ dropdown rồi `F5`

### 4. **Run Current File**

- Chạy file Go đang mở
- Shortcut: Select từ dropdown rồi `F5`

## ⚙️ Tasks (Ctrl+Shift+P → "Tasks: Run Task")

### Build Tasks

**Build Worker** (Default Build - `Ctrl+Shift+B`)

```
go build -o warehouse-worker.exe
```

**Clean Build**

```
Remove file warehouse-worker.exe
```

**Build and Run**

```
Build → Run binary
```

### Run Tasks

**Run Worker**

```
go run main.go
```

**Test Database Connection**

```
go run main.go --test-db
```

**Run Binary**

```
.\warehouse-worker.exe
```

### Maintenance Tasks

**Go: Tidy**

```
go mod tidy
```

**Go: Test All**

```
go test ./...
```

## 🚀 Cách sử dụng nhanh

### Debug Worker

1. Nhấn `F5` hoặc click vào Debug icon (▶️) bên trái
2. Chọn "Run Worker" từ dropdown
3. Nhấn `F5` để chạy

### Test Database

1. `Ctrl+Shift+P` → "Tasks: Run Task"
2. Chọn "Test Database Connection"

### Build Project

1. `Ctrl+Shift+B` (default build task)
2. Hoặc `Ctrl+Shift+P` → "Tasks: Run Build Task"

### Set Breakpoint

1. Click vào gutter (left side) của dòng code bất kỳ
2. Chọn "Debug Worker" configuration
3. Nhấn `F5`
4. Worker sẽ dừng tại breakpoint

## 📝 Settings

VSCode settings đã được cấu hình:

- ✅ Auto format on save
- ✅ Auto organize imports
- ✅ Go language server enabled
- ✅ Tab size = 4 (Go standard)
- ✅ Use tabs (not spaces)

## 💡 Tips

### Quick Test

```
Ctrl+Shift+P → Tasks: Run Task → Test Database Connection
```

### Quick Build

```
Ctrl+Shift+B
```

### Quick Run

```
F5
```

### Stop Debug

```
Shift+F5
```

## 🔍 Keyboard Shortcuts Reference

| Shortcut       | Action            |
| -------------- | ----------------- |
| `F5`           | Start Debugging   |
| `Shift+F5`     | Stop Debugging    |
| `Ctrl+Shift+B` | Build (default)   |
| `Ctrl+Shift+P` | Command Palette   |
| `F9`           | Toggle Breakpoint |
| `F10`          | Step Over         |
| `F11`          | Step Into         |
| `Shift+F11`    | Step Out          |

## 📂 Files Created

```
.vscode/
├── launch.json      # Debug configurations
├── tasks.json       # Task definitions
└── settings.json    # Workspace settings
```

Tất cả files được commit vào Git (đã remove `.vscode/` khỏi `.gitignore`).
