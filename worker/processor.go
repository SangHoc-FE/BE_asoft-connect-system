package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"asoft-connect-system/database"
	"asoft-connect-system/internal/mapper"
	"asoft-connect-system/internal/model"

	"go.uber.org/zap"
)

// Processor xử lý giao dịch và tích hợp bên thứ ba
type Processor struct {
	DataContext *database.DataContext
	Logger      *zap.Logger
	APIConfig   APIConfig
	HTTPClient  *http.Client
}

// APIConfig cấu hình API bên thứ ba
type APIConfig struct {
	Endpoint             string
	ImportEndpoint       string
	ExportEndpoint       string
	DeleteImportEndpoint string
	DeleteExportEndpoint string
	ApiKey               string
	Timeout              int
	RetryCount           int
	UserUpdateEndpoint          string
	UserUpdateIsUserMES         int
	RelocationEndpoint          string
	RelocationSourceWarehouseID string
}

// NewProcessor tạo processor xử lý giao dịch mới
func NewProcessor(dataContext *database.DataContext, logger *zap.Logger, apiConfig APIConfig) *Processor {
	return &Processor{
		DataContext: dataContext,
		Logger:      logger,
		APIConfig:   apiConfig,
		HTTPClient: &http.Client{
			Timeout: time.Duration(apiConfig.Timeout) * time.Second,
		},
	}
}

// Process xử lý một giao dịch
func (p *Processor) Process(tx model.TransactionLog) (string, error) {
	// Phân loại và chuyển đổi giao dịch theo loại
	payload, err := p.classifyAndTransform(tx)
	if err != nil {
		p.Logger.Error("Không thể phân loại/chuyển đổi giao dịch",
			zap.Int64("id", tx.ID),
			zap.Error(err),
		)
		return "", err
	}

	// Xác định loại API cần gọi
	// Xác định loại API cần gọi
	apiType := p.determineAPIType(tx.System, tx.TransCode, tx.Action)

	// Gửi đến API bên thứ ba với retry logic
	msg, err := p.sendToAPI(payload, apiType)
	if err != nil {
		p.Logger.Error("Không thể gửi đến API",
			zap.Int64("id", tx.ID),
			zap.Error(err),
		)
		return msg, err
	}

	return msg, nil
}

// ... (existing code for determineAPIType, classifyAndTransform) ...
// NOTE: I cannot use "..." in replacement content, I must replace the exact lines I want to change.
// But sendToAPI is far down. I should probably do two separate replacements or one large one.
// Let's do two replacements. First Process, then sendToAPI.

// determineAPIType xác định loại API dựa trên mã giao dịch và hệ thống
func (p *Processor) determineAPIType(system string, transCode string, action string) string {
	// Logic xác định dựa trên System trước
	if system == "NVL" || system == "KOUBAI" {
		if transCode == model.TransCodeKoubaiExport { // "002"
			return "RELOCATION"
		}
		if transCode == model.TransCodeKoubaiImport {
			return "IMPORT"
		}
	}

	// Logic xác định Import vs Export cho các hệ thống khác (WMS, FE)
	switch transCode {
	case model.TransCodeImportNormal, model.TransCodeReturnImport, model.TransCodeImportReturnedRepair, model.TransCodeScrapImport, model.TransCodeImportInventoryAdditional:
		return "IMPORT"
	case model.TransCodeExportNormal, model.TransCodeInternalExport, model.TransCodeScrapExport, model.TransCodeExportInventoryAdditional, model.TransCodeExpiredExport, model.TransCodePWExportReturn:
		return "EXPORT"
	default:
		// Default fallback based on action or other logic if needed
		if action == "WMS" {
			return "DEFAULT"
		}
		return "DEFAULT"
	}
}

// classifyAndTransform phân loại giao dịch và chuyển đổi sang định dạng API
func (p *Processor) classifyAndTransform(tx model.TransactionLog) (map[string]interface{}, error) {
	// Parse nội dung JSON
	var content map[string]interface{}
	if tx.Content != nil && *tx.Content != "" {
		if err := json.Unmarshal([]byte(*tx.Content), &content); err != nil {
			content = map[string]interface{}{
				"raw": *tx.Content,
			}
		}
	} else {
		content = map[string]interface{}{}
	}

	// Xây dựng payload dựa trên loại và action giao dịch
	payload := map[string]interface{}{
		"transaction_id": tx.TransactionID,
		"trans_code":     tx.TransCode,
		"action":         tx.Action,
		"system":         tx.System,
		"timestamp":      tx.CreatedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
		"data":           content,
	}

	// Xác định System để xử lý (WMS, FE, KOUBAI)
	// Nếu tx.System trống (log cũ), fallback dùng tx.Action để tương thích ngược
	procSystem := tx.System
	if procSystem == "" {
		procSystem = tx.Action
	}

	// Thêm các trường phân loại theo TRANS_CODE
	switch procSystem {
	/*
		|--------------------------------------------------------------------------
		| WMS SYSTEM SECTION
		|--------------------------------------------------------------------------
	*/
	case "WMS":
		// Safety check: ensure DB connection exists
		if p.DataContext.MES == nil {
			return nil, fmt.Errorf("WMS system not enabled (no DB connection)")
		}

		switch tx.TransCode {
		case model.TransCodeImportNormal: // "001"
			payload["category"] = "import_normal"
			payload["operation_type"] = "purchase_receipt"

			// Lấy dữ liệu theo cách MES cho 001 (đã trả về struct ASoftImportWarehouse)
			transData, err := p.DataContext.MES.FetchImportNormalData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu nhập kho 001", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapImportToASoft(transData)
			}

		case model.TransCodeExportNormal, model.TransCodeFixedExport: // "002", "112"
			payload["category"] = "export_normal"
			payload["operation_type"] = "sales_shipment"

			// Lấy dữ liệu theo cách MES cho 002/112
			transData := &model.ExportData{}
			var err error
			if strings.HasPrefix(tx.TransactionID, "002") || tx.TransCode == model.TransCodeExportNormal {
				transData, err = p.DataContext.MES.FetchExportNormalData(tx.TransactionID, p.Logger)
			} else if strings.HasPrefix(tx.TransactionID, "112") || tx.TransCode == model.TransCodeFixedExport {
				transData, err = p.DataContext.MES.FetchFixedExportData(tx.TransactionID, p.Logger)
			}
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu xuất kho 002/112", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapExportToASoft(transData)
			}

		case model.TransCodeReturnImport: // "101"
			payload["category"] = "return_import"
			payload["operation_type"] = "customer_return"

			// Lấy dữ liệu theo cách MES cho 101
			transData, err := p.DataContext.MES.FetchReturnImportData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu nhập trả về 101", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapImportToASoft(transData)
			}

		case model.TransCodeImportReturnedRepair: // "111"
			payload["category"] = "return_import"
			payload["operation_type"] = "returned_repair_receipt"

			transData, err := p.DataContext.MES.FetchImportReturnedRepairData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu nhập hàng trả về đã sửa 111", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapImportToASoft(transData)
			}

		case model.TransCodeInternalExport: // "102"
			payload["category"] = "internal_export"
			payload["operation_type"] = "internal_return_shipment"

			transData, err := p.DataContext.MES.FetchInternalExportData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu xuất nội bộ 102", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapExportToASoft(transData)
			}
		case model.TransCodeScrapImport: // "121"
			payload["category"] = "scrap_import"
			payload["operation_type"] = "scrap_receipt"

			transData, err := p.DataContext.MES.FetchScrapImportData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu nhập báo phế 121", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapImportToASoft(transData)
			}
		case model.TransCodeScrapExport: // "122"
			payload["category"] = "scrap_export"
			payload["operation_type"] = "scrap_shipment"

			transData, err := p.DataContext.MES.FetchScrapExportData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu xuất báo phế 122", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapExportToASoft(transData)
			}
		case model.TransCodeExpiredExport: // "222"
			payload["category"] = "scrap_export"
			payload["operation_type"] = "expired_scrap_shipment"

		case model.TransCodeInternalSplitExport: // "302"
			payload["category"] = "internal_export"
			payload["operation_type"] = "split_shipment"

			transData, err := p.DataContext.MES.FetchInternalSplitExportData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu xuất nội bộ tách lẻ 302", zap.Error(err))
			} else if transData != nil {
				payload["data_mes"] = transData
				payload["asoft_payload"] = mapper.MapExportToASoft(transData)
			}
		case model.TransCodeImportInventoryAdditional: // "031"
			payload["category"] = "inventory_additional"
			payload["operation_type"] = "import_adjustment"

			transData, err := p.DataContext.MES.FetchImportInventoryAdditionalData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu nhập bổ sung kiểm kê 031", zap.Error(err))
			} else {
				payload["data_mes"] = transData
			}
		case model.TransCodeExportInventoryAdditional: // "032"
			payload["category"] = "inventory_additional"
			payload["operation_type"] = "export_adjustment"

			transData, err := p.DataContext.MES.FetchExportInventoryAdditionalData(tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu xuất bổ sung kiểm kê 032", zap.Error(err))
			} else {
				payload["data_mes"] = transData
			}
		default:
			payload["category"] = "warehouse_other"
			payload["operation_type"] = "unclassified"
			p.Logger.Warn("Mã giao dịch WMS không xác định", zap.String("trans_code", tx.TransCode))
		}

	/*
		|--------------------------------------------------------------------------
		| FE SYSTEM SECTION
		|--------------------------------------------------------------------------
	*/
	case "FE":
		// Safety check: ensure DB connection exists
		if p.DataContext.MES == nil {
			return nil, fmt.Errorf("FE system not enabled (no DB connection)")
		}

		// Xử lý cho FE
		switch tx.TransCode {
		case model.TransCodeExportNormal: // "002"
			// Call FE Fetch
			transData, err := p.DataContext.MES.FetchFEExportNormalData(context.Background(), tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu FE xuất kho 002", zap.Error(err))
			} else {
				payload["data_fe"] = transData
			}
		case model.TransCodeImportNormal: // "001"
			// Call FE Fetch for Import Normal
			transData, err := p.DataContext.MES.FetchFEImportNormalData(context.Background(), tx.TransactionID, p.Logger)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu FE nhập kho 001", zap.Error(err))
			} else {
				payload["data_fe"] = transData
			}

		default:
			p.Logger.Warn("Mã giao dịch FE chưa được hỗ trợ", zap.String("trans_code", tx.TransCode))
		}

	/*
		|--------------------------------------------------------------------------
		| KOUBAI (NVL) SYSTEM SECTION
		|--------------------------------------------------------------------------
	*/
	case "NVL", "KOUBAI":
		// Xử lý cho Nguyên Vật Liệu (Koubai trực tiếp)
		// Phân loại theo Action: INSERT, UPDATE, DELETE
		switch tx.Action {
		case "DELETE":
			// Gọi hàm xóa mới, truyền vào tx.Content để lấy metadata JSON
			transData, err := p.DataContext.Koubai.FetchKoubaiDeleteData(tx.TransactionID, tx.TransCode, tx.Content)
			if err != nil {
				p.Logger.Warn("Không thể lấy dữ liệu Koubai Xóa", zap.Error(err))
			} else if transData != nil {
				payload["data_koubai_delete"] = transData
				payload["asoft_payload"] = transData
			}
		default: // INSERT, UPDATE hoặc mặc định cũ
			switch tx.TransCode {
			case model.TransCodeKoubaiImport:
				transData, err := p.DataContext.Koubai.FetchKoubaiImportData(tx.TransactionID)
				if err != nil {
					p.Logger.Warn("Không thể lấy dữ liệu Koubai Nhập (NK)", zap.Error(err))
				} else if transData != nil {
					payload["data_koubai"] = transData
					payload["asoft_payload"] = mapper.MapImportToASoft(transData)
				}
			case model.TransCodeKoubaiExport:
				transData, err := p.DataContext.Koubai.FetchKoubaiExportData(tx.TransactionID)
				if err != nil {
					p.Logger.Warn("Không thể lấy dữ liệu Koubai Xuất (XK)", zap.Error(err))
				} else if transData != nil {
					payload["data_koubai"] = transData
					// Implement logic chuyển kho (Relocation) cho Koubai Export
					payload["asoft_payload"] = mapper.MapExportToRelocation(transData, p.APIConfig.RelocationSourceWarehouseID)
				}
			default:
				p.Logger.Warn("Mã giao dịch Koubai chưa được hỗ trợ", zap.String("trans_code", tx.TransCode))
			}
		}

	default:
		p.Logger.Warn("System/Action không xác định", zap.String("system", procSystem), zap.String("action", tx.Action))
	}

	return payload, nil
}

// sendToAPI gửi payload đến API bên thứ ba với retry logic
func (p *Processor) sendToAPI(payload map[string]interface{}, apiType string) (string, error) {
	var endpoint string
	method := "POST"

	// Kiểm tra nếu là Action DELETE thì đổi method và endpoint
	action, _ := payload["action"].(string)
	if action == "DELETE" {
		method = "DELETE"
		switch apiType {
		case "IMPORT":
			endpoint = p.APIConfig.DeleteImportEndpoint
		case "EXPORT":
			endpoint = p.APIConfig.DeleteExportEndpoint
		case "RELOCATION":
			// Mặc định dùng DeleteExportEndpoint hoặc một endpoint Delete riêng nếu có.
			// Hiện tại mapping về DeleteExportEndpoint cho koubai export cũ
			endpoint = p.APIConfig.DeleteExportEndpoint
		default:
			endpoint = p.APIConfig.DeleteImportEndpoint
		}
	} else {
		switch apiType {
		case "IMPORT":
			endpoint = p.APIConfig.ImportEndpoint
		case "EXPORT":
			endpoint = p.APIConfig.ExportEndpoint
		case "RELOCATION":
			endpoint = p.APIConfig.RelocationEndpoint
		default:
			endpoint = p.APIConfig.Endpoint
		}
	}

	if endpoint == "" {
		// Fallback to default endpoint if specific one is not set (e.g. for DEFAULT case or missing config)
		endpoint = p.APIConfig.Endpoint
	}

	if endpoint == "" {
		p.Logger.Warn("API endpoint chưa cấu hình, bỏ qua gửi API", zap.String("apiType", apiType))
		return "API endpoint not configured", nil
	}

	// Extract the actual data to send (prefer asoft_payload if present)
	var dataToSend interface{} = payload
	if asoft, ok := payload["asoft_payload"]; ok {
		dataToSend = asoft
	}

	jsonData, err := json.MarshalIndent(dataToSend, "", "  ") // Prettify request
	if err != nil {
		return "", fmt.Errorf("không thể marshal payload: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= p.APIConfig.RetryCount; attempt++ {
		p.Logger.Debug("Đang gửi đến API",
			zap.String("endpoint", endpoint),
			zap.String("method", method),
			zap.String("type", apiType),
			zap.Int("attempt", attempt),
		)

		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(p.APIConfig.Timeout)*time.Second)
		req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewBuffer(jsonData))
		if err != nil {
			cancel()
			lastErr = err
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		if p.APIConfig.ApiKey != "" {
			req.Header.Set("api-key", p.APIConfig.ApiKey)
		}

		resp, err := p.HTTPClient.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			p.Logger.Warn("API request thất bại",
				zap.Int("attempt", attempt),
				zap.Error(err),
			)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()

		// Prettify response
		prettyBody := p.prettifyJSON(body)

		// Trích xuất thông báo lỗi chi tiết nếu có
		detailMsgs := ""
		var errResp model.ASoftErrorResponse
		if err := json.Unmarshal(body, &errResp); err == nil && len(errResp.Error.Messages) > 0 {
			var msgs []string
			for _, m := range errResp.Error.Messages {
				msgs = append(msgs, fmt.Sprintf("- %s", m.Description))
			}
			detailMsgs = "\nChi tiết lỗi:\n" + strings.Join(msgs, "\n")
		}

		baseMsg := fmt.Sprintf("Status %d\nResponse:\n%s%s", resp.StatusCode, prettyBody, detailMsgs)
		responseMsg := fmt.Sprintf("Request Payload:\n%s\n\n%s", string(jsonData), baseMsg)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			p.Logger.Info("Gửi API thành công",
				zap.Int("statusCode", resp.StatusCode),
				zap.String("response", prettyBody+detailMsgs),
			)
			return responseMsg, nil
		}

		lastErr = fmt.Errorf("%s", baseMsg)

		p.Logger.Warn("API trả về lỗi",
			zap.Int("statusCode", resp.StatusCode),
			zap.String("response", string(body)),
			zap.Int("attempt", attempt),
		)

		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return responseMsg, fmt.Errorf("Request Payload:\n%s\n\nError Info:\n%w", string(jsonData), lastErr)
		}

		time.Sleep(time.Duration(attempt) * time.Second)
	}

	return "", fmt.Errorf("thất bại sau %d lần thử.\nRequest Payload:\n%s\n\nError Info:\n%w",
		p.APIConfig.RetryCount, string(jsonData), lastErr)
}

// prettifyJSON làm đẹp chuỗi JSON để lưu log dễ nhìn hơn
func (p *Processor) prettifyJSON(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	var b bytes.Buffer
	if err := json.Indent(&b, data, "", "  "); err != nil {
		return string(data) // Trả về nguyên bản nếu không phải JSON
	}
	return b.String()
}

// ProcessUserTrigger xử lý một dòng trigger từ MySQL
func (p *Processor) ProcessUserTrigger(t model.MySQLTrigger) error {
	p.Logger.Info("Bắt đầu xử lý trigger user", zap.Int64("id", t.ID), zap.String("userName", t.UniqueValue))

	// Chuẩn bị payload
	// employeeIDs là Unique_Value, isUserMES lấy từ config
	employeeIDs := t.UniqueValue
	isUserMES := p.APIConfig.UserUpdateIsUserMES

	// Gọi API Asoft
	respData, err := p.UpdateIsUserMES(employeeIDs, isUserMES)

	// Chuẩn bị thông tin log cho DB
	syncLog := map[string]interface{}{
		"request": map[string]interface{}{
			"employeeIDs": employeeIDs,
			"isUserMES":   isUserMES,
		},
		"response": respData,
	}

	status := model.StatusDone
	if err != nil {
		syncLog["error"] = err.Error()
		status = model.StatusFailed
		p.Logger.Error("Lỗi khi gọi API Asoft cho user", zap.String("user", employeeIDs), zap.Error(err))
	}

	// Format JSON đẹp để lưu vào DB (như yêu cầu của user)
	syncLogJSON, _ := json.MarshalIndent(syncLog, "", "  ")

	// Cập nhật kết quả vào MySQL
	if updateErr := p.DataContext.UpdateMySQLTriggerStatus(t.ID, string(syncLogJSON), status); updateErr != nil {
		p.Logger.Error("Không thể cập nhật trạng thái trigger MySQL", zap.Int64("id", t.ID), zap.Error(updateErr))
		return updateErr
	}

	return err
}

// UpdateIsUserMES gọi API UpdateIsUserMES của Asoft
func (p *Processor) UpdateIsUserMES(employeeIDs string, isUserMES int) (interface{}, error) {
	endpoint := p.APIConfig.UserUpdateEndpoint
	if endpoint == "" {
		endpoint = "/api/v2/HRM/HRMF2211_AP/UpdateIsUserMES" // Default fallback
	}

	// Đảm bảo endpoint bắt đầu bằng / nếu không phải full URL
	if !strings.HasPrefix(endpoint, "http") {
		// Tìm host từ các endpoint khác
		host := ""
		if p.APIConfig.ImportEndpoint != "" {
			parts := strings.Split(p.APIConfig.ImportEndpoint, "/api/")
			if len(parts) > 0 {
				host = parts[0]
			}
		} else if p.APIConfig.Endpoint != "" {
			parts := strings.Split(p.APIConfig.Endpoint, "/api/")
			if len(parts) > 0 {
				host = parts[0]
			}
		}
		endpoint = host + endpoint
	}

	data := map[string]interface{}{
		"employeeIDs": employeeIDs,
		"isUserMES":   isUserMES,
	}

	jsonData, _ := json.Marshal(data)

	var lastErr error
	var respData interface{}

	// Retry logic
	for attempt := 1; attempt <= p.APIConfig.RetryCount; attempt++ {
		p.Logger.Debug("Gửi API User Update",
			zap.String("url", endpoint),
			zap.Int("attempt", attempt),
		)

		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(p.APIConfig.Timeout)*time.Second)

		req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
		if err != nil {
			cancel()
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		if p.APIConfig.ApiKey != "" {
			req.Header.Set("api-key", p.APIConfig.ApiKey)
		}

		resp, err := p.HTTPClient.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			p.Logger.Warn("API User Update thất bại",
				zap.Int("attempt", attempt),
				zap.Error(err),
			)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()

		json.Unmarshal(body, &respData)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return respData, nil
		}

		lastErr = fmt.Errorf("API returned status code %d", resp.StatusCode)
		p.Logger.Warn("API User Update trả về lỗi",
			zap.Int("statusCode", resp.StatusCode),
			zap.Int("attempt", attempt),
		)
		time.Sleep(time.Duration(attempt) * time.Second)
	}

	return respData, lastErr
}

// ProcessOracleUserLog xử lý một dòng user log từ Oracle MAS999_USER_LOG
func (p *Processor) ProcessOracleUserLog(log model.OracleUserLog) error {
	if p.DataContext.Koubai == nil {
		return fmt.Errorf("Koubai database connection is not initialized")
	}
	p.Logger.Info("Bắt đầu xử lý Oracle user log", zap.Int64("id", log.ID), zap.String("userID", log.UserID))

	// Validate VALUE_1 (after trim) equals '13'
	if log.Value1 == nil {
		errMsg := "VALUE_1 is NULL"
		p.Logger.Error(errMsg, zap.Int64("id", log.ID))
		_ = p.DataContext.Koubai.UpdateOracleUserLogStatus(log.ID, errMsg, model.StatusFailed)
		return fmt.Errorf("%s", errMsg)
	}

	trimmedValue := strings.TrimSpace(*log.Value1)
	if trimmedValue != "13" {
		errMsg := fmt.Sprintf("VALUE_1 validation failed: expected '13', got '%s'", trimmedValue)
		p.Logger.Error(errMsg, zap.Int64("id", log.ID))
		_ = p.DataContext.Koubai.UpdateOracleUserLogStatus(log.ID, errMsg, model.StatusFailed)
		return fmt.Errorf("%s", errMsg)
	}

	// Chuẩn bị payload
	// employeeIDs là USER_ID, isUserMES lấy từ config
	employeeIDs := log.UserID
	isUserMES := p.APIConfig.UserUpdateIsUserMES

	// Gọi API Asoft
	respData, err := p.UpdateIsUserMES(employeeIDs, isUserMES)

	// Chuẩn bị thông tin log cho DB
	syncLog := map[string]interface{}{
		"request": map[string]interface{}{
			"employeeIDs": employeeIDs,
			"isUserMES":   isUserMES,
			"value1":      trimmedValue,
		},
		"response": respData,
	}

	status := model.StatusDone
	if err != nil {
		syncLog["error"] = err.Error()
		status = model.StatusFailed
		p.Logger.Error("Lỗi khi gọi API Asoft cho Oracle user log", zap.String("userID", employeeIDs), zap.Error(err))
	}

	// Format JSON đẹp để lưu vào DB
	syncLogJSON, _ := json.MarshalIndent(syncLog, "", "  ")

	// Cập nhật kết quả vào Oracle (Koubai)
	if updateErr := p.DataContext.Koubai.UpdateOracleUserLogStatus(log.ID, string(syncLogJSON), status); updateErr != nil {
		p.Logger.Error("Không thể cập nhật trạng thái Oracle user log", zap.Int64("id", log.ID), zap.Error(updateErr))
		return updateErr
	}

	return err
}
