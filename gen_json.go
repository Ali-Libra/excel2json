package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

var factionMap = map[string]int{
	"魏": 1,
	"蜀": 2,
	"吴": 3,
	"群": 4,
	"兵": 5,
}

var factionColCandidates = map[string]bool{
	"CloutId": true,
	"阵营":      true,
	"势力":      true,
	"camp":    true,
}

type Processor func(interface{}) (interface{}, error)

var specialProcessors = make(map[string]Processor)

func registerProcessor(tableName string, processor Processor) {
	specialProcessors[strings.ToLower(tableName)] = processor
}

func init() {
	registerProcessor("hero_info", execHeroInfo)
	registerProcessor("skill_info", execSkillInfo)
}

func applyFactionMap(rows [][]interface{}, headers []string) {
	hitCols := []int{}
	for i, header := range headers {
		if factionColCandidates[strings.TrimSpace(header)] {
			hitCols = append(hitCols, i)
		}
	}

	for _, row := range rows {
		for _, colIdx := range hitCols {
			if colIdx >= len(row) {
				continue
			}
			val, ok := row[colIdx].(string)
			if !ok {
				continue
			}
			if mapped, exists := factionMap[val]; exists {
				row[colIdx] = mapped
			}
		}
	}
}

func checkDuplicateIds(rows [][]interface{}, idCol int) error {
	idMap := make(map[interface{}]bool)
	for _, row := range rows {
		if idCol >= len(row) {
			continue
		}
		id := row[idCol]
		if id == nil {
			continue
		}
		if idMap[id] {
			return fmt.Errorf("重复的ID: %v", id)
		}
		idMap[id] = true
	}
	return nil
}

func fillValueByType(value interface{}, dtype string) interface{} {
	if value == nil {
		return nil
	}

	switch dtype {
	case "int_slice", "str_slice", "list":
		strVal, ok := value.(string)
		if ok {
			if strings.HasPrefix(strVal, "[") && strings.HasSuffix(strVal, "]") {
				var list []interface{}
				if err := json.Unmarshal([]byte(strVal), &list); err == nil {
					return list
				}
			}
			if strVal != "" {
				return []string{strVal}
			}
			return nil
		}
		return value

	case "str", "string":
		strVal, ok := value.(string)
		if ok {
			stripped := strings.TrimSpace(strVal)
			if stripped != "" {
				return stripped
			}
			return nil
		}
		return fmt.Sprintf("%v", value)

	case "int", "int64":
		switch v := value.(type) {
		case int:
			return v
		case float64:
			return int(v)
		case string:
			val, err := strconv.Atoi(strings.TrimSpace(v))
			if err == nil {
				return val
			}
		}
		return nil

	case "float", "float64", "double":
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case string:
			val, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
			if err == nil {
				return val
			}
		}
		return nil
	}

	return value
}

func processTable(rows [][]interface{}, headers []string, typeInfo []string) []map[string]interface{} {
	var records []map[string]interface{}

	for _, row := range rows {
		record := make(map[string]interface{})
		for colIdx, header := range headers {
			if colIdx >= len(row) {
				continue
			}
			dtype := "str"
			if colIdx < len(typeInfo) {
				dtype = fmt.Sprintf("%v", typeInfo[colIdx])
			}
			value := fillValueByType(row[colIdx], dtype)
			if value != nil {
				record[header] = value
			}
		}
		records = append(records, record)
	}

	return records
}

func processKvTable(rows [][]interface{}, headers []string) (map[string]interface{}, error) {
	records := make(map[string]interface{})
	keyCol := -1
	valueCol := -1

	for i, header := range headers {
		lowerHeader := strings.TrimSpace(strings.ToLower(header))
		if lowerHeader == "key" {
			keyCol = i
		} else if lowerHeader == "value" {
			valueCol = i
		}
	}

	if keyCol == -1 || valueCol == -1 {
		return nil, errors.New("表格必须包含'key'和'value'列")
	}

	for _, row := range rows {
		if keyCol >= len(row) || valueCol >= len(row) {
			continue
		}

		keyVal := row[keyCol]
		if keyVal == nil {
			continue
		}
		keyStr, ok := keyVal.(string)
		if !ok {
			keyStr = fmt.Sprintf("%v", keyVal)
		}
		keyStr = strings.TrimSpace(keyStr)
		if keyStr == "" {
			continue
		}

		valueVal := row[valueCol]
		if valueVal == nil {
			continue
		}

		processedVal := processValue(valueVal)
		records[keyStr] = processedVal
	}

	return records, nil
}

func processValue(value interface{}) interface{} {
	strVal, ok := value.(string)
	if !ok {
		return value
	}

	strVal = strings.TrimSpace(strVal)
	if strVal == "" {
		return nil
	}

	if strings.HasPrefix(strVal, "\"") && strings.HasSuffix(strVal, "\"") && len(strVal) >= 2 {
		strVal = strVal[1 : len(strVal)-1]
	}

	lowerVal := strings.ToLower(strVal)
	if lowerVal == "true" {
		return true
	}
	if lowerVal == "false" {
		return false
	}
	if lowerVal == "null" || lowerVal == "none" {
		return nil
	}

	if strings.HasPrefix(strVal, "[") && strings.HasSuffix(strVal, "]") {
		var list []interface{}
		if err := json.Unmarshal([]byte(strVal), &list); err == nil {
			return list
		}
	}

	if num, err := strconv.Atoi(strVal); err == nil {
		return num
	}
	if num, err := strconv.ParseFloat(strVal, 64); err == nil {
		return num
	}

	return strVal
}

func execHeroInfo(data interface{}) (interface{}, error) {
	records, ok := data.([]map[string]interface{})
	if !ok {
		return nil, errors.New("invalid data type for hero_info processor")
	}

	result := make(map[string]map[string]interface{})
	topLevelFields := map[string]bool{
		"id":       true,
		"heroname": true,
		"isopen":   true,
		"isopen_5": true,
		"aiuse":    true,
		"aiuse_5":  true,
		"皮肤":       true,
	}

	for _, record := range records {
		newRecord := make(map[string]interface{})
		baseInfo := make(map[string]interface{})
		var skins []map[string]interface{}

		for key, value := range record {
			lowerKey := strings.ToLower(key)
			if topLevelFields[lowerKey] {
				newRecord[key] = value
				continue
			}

			if strings.HasPrefix(lowerKey, "skin") {
				strVal, ok := value.(string)
				if ok {
					parts := strings.Split(strVal, "|")
					if len(parts) == 2 {
						propid, err := strconv.Atoi(parts[0])
						if err == nil {
							skins = append(skins, map[string]interface{}{
								"propid":   propid,
								"propname": parts[1],
							})
						}
					}
				}
				continue
			}

			if value != nil {
				baseInfo[key] = value
			}
		}

		newRecord["baseinfo"] = baseInfo
		if len(skins) > 0 {
			newRecord["skin"] = skins
		}

		if id, ok := newRecord["id"]; ok {
			result[fmt.Sprintf("%v", id)] = newRecord
		}
	}

	return result, nil
}

func execSkillInfo(data interface{}) (interface{}, error) {
	return data, nil
}

func ProcessExcelToJSON(excelFile string, outputDir string) (string, error) {
	if _, err := os.Stat(excelFile); os.IsNotExist(err) {
		return "", errors.New("文件不存在: " + excelFile)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", err
	}

	f, err := excelize.OpenFile(excelFile)
	if err != nil {
		return "", err
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return "", errors.New("表格中没有工作表")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return "", err
	}

	if len(rows) < 3 {
		return "", errors.New("表格内容不足")
	}

	typeRow := rows[1]
	headerRow := rows[2]
	dataRows := rows[3:]

	headers := make([]string, len(headerRow))
	for i, h := range headerRow {
		headers[i] = strings.TrimSpace(h)
	}

	typeInfo := make([]string, len(typeRow))
	for i, t := range typeRow {
		typeInfo[i] = strings.TrimSpace(t)
	}

	convertedRows := make([][]interface{}, len(dataRows))
	for i, row := range dataRows {
		convertedRow := make([]interface{}, len(row))
		for j, cell := range row {
			convertedRow[j] = cell
		}
		convertedRows[i] = convertedRow
	}

	applyFactionMap(convertedRows, headers)

	for i, row := range convertedRows {
		for j, _ := range headers {
			if j >= len(row) {
				continue
			}
			dtype := "str"
			if j < len(typeInfo) {
				dtype = typeInfo[j]
			}
			convertedRows[i][j] = fillValueByType(row[j], dtype)
		}
	}

	tableName := strings.TrimSuffix(filepath.Base(excelFile), filepath.Ext(excelFile))

	var jsonData interface{}
	var idCol int = -1
	for i, h := range headers {
		if strings.TrimSpace(strings.ToLower(h)) == "id" {
			idCol = i
			break
		}
	}

	if idCol != -1 {
		if err := checkDuplicateIds(convertedRows, idCol); err != nil {
			return "", err
		}
	}

	hasKey := false
	hasValue := false
	for _, h := range headers {
		lowerH := strings.TrimSpace(strings.ToLower(h))
		if lowerH == "key" {
			hasKey = true
		} else if lowerH == "value" {
			hasValue = true
		}
	}

	if hasKey && hasValue && len(headers) >= 2 {
		kvData, err := processKvTable(convertedRows, headers)
		if err != nil {
			return "", err
		}
		jsonData = kvData
	} else {
		tableData := processTable(convertedRows, headers, typeInfo)
		jsonData = tableData
	}

	if processor, exists := specialProcessors[strings.ToLower(tableName)]; exists {
		processedData, err := processor(jsonData)
		if err != nil {
			return "", err
		}
		jsonData = processedData
	}

	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // 🔑 关键：关闭 & < > 转义

	if err := enc.Encode(jsonData); err != nil {
		return "", err
	}

	jsonBytes := []byte(strings.TrimRight(buf.String(), "\n"))
	jsonStr := string(jsonBytes)
	jsonFile := filepath.Join(outputDir, tableName+".json")
	if err := os.WriteFile(jsonFile, jsonBytes, 0644); err != nil {
		return "", err
	}

	return jsonStr, nil
}
