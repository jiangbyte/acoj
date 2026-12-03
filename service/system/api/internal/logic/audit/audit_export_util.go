package audit

import (
	"bytes"
	"encoding/csv"
	"strings"
	"time"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
)

const maxExportSpan = 31 * 24 * time.Hour

// parseExportRange 解析导出时间窗：必填、to 须晚于 from、跨度不超过 31 天；返回半开区间 [from, to)。
func parseExportRange(fromStr, toStr string) (from, to time.Time, err error) {
	fromStr = strings.TrimSpace(fromStr)
	toStr = strings.TrimSpace(toStr)
	if fromStr == "" || toStr == "" {
		return time.Time{}, time.Time{}, errorx.New(400, "请提供导出起止时间 created_from / created_to")
	}
	from, err = time.ParseInLocation(convert.TimeLayout, fromStr, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errorx.New(400, "created_from 格式须为 2006-01-02 15:04:05")
	}
	to, err = time.ParseInLocation(convert.TimeLayout, toStr, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errorx.New(400, "created_to 格式须为 2006-01-02 15:04:05")
	}
	if !to.After(from) {
		return time.Time{}, time.Time{}, errorx.New(400, "结束时间须晚于开始时间")
	}
	if to.Sub(from) > maxExportSpan {
		return time.Time{}, time.Time{}, errorx.New(400, "单次导出时间跨度不得超过 31 天")
	}
	return from, to, nil
}

func writeCSV(headers []string, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	// Excel 友好 UTF-8 BOM
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)
	if err := w.Write(headers); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
