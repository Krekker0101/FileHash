package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/example/image-excel-service/internal/config"
	"github.com/example/image-excel-service/internal/services/excel"
	"github.com/example/image-excel-service/internal/services/storage"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ExcelRoutes struct {
	cfg *config.Config
	log *zap.Logger
	db  *gorm.DB
}

func NewExcelRoutes(cfg *config.Config, log *zap.Logger, db *gorm.DB) *ExcelRoutes {
	return &ExcelRoutes{cfg: cfg, log: log, db: db}
}

type excelResp struct {
	Status string `json:"status"`
	Path   string `json:"path"`
}

func (e *ExcelRoutes) JSONToExcel(w http.ResponseWriter, r *http.Request) {
	var input map[string][]any
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	var rows int = -1
	for _, v := range input {
		if rows == -1 {
			rows = len(v)
		} else if rows != len(v) {
			httpError(w, http.StatusBadRequest, "all arrays must have equal length")
			return
		}
	}
	if rows < 0 {
		httpError(w, http.StatusBadRequest, "empty JSON")
		return
	}
	monthFolder := monthRu(time.Now()) + fmt.Sprintf(" %d", time.Now().Year())
	pathRel, err := excel.BuildAndSave(e.cfg.UploadsDir, monthFolder, "excel_dynamic", input)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to build excel")
		return
	}
	_ = storage.RecordFile(e.db, "excel-"+fmt.Sprint(time.Now().UnixNano()), "generated.xlsx", pathRel, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", 0)
	writeJSON(w, http.StatusOK, excelResp{Status: "success", Path: pathRel})
}

func monthRu(t time.Time) string {
	months := []string{"Января", "Февраля", "Марта", "Апреля", "Мая", "Июня", "Июля", "Августа", "Сентября", "Октября", "Ноября", "Декабря"}
	return months[int(t.Month())-1]
}
