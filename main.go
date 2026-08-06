// go-csv 是处理 CSV 的小工具。
// 子命令：
//   stats  统计行数、列数、各列是否全为数字
//   sum    对某数值列求和  -col 列名或列号(从1起)
//   mean   对某数值列求均值
//   max    某数值列的最大值
//   min    某数值列的最小值
//   filter 按某列等于某值筛选行  -col -val
//   sort   按某列排序(数值列按大小，文本列按字典序)  -col [-desc]
package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func usage() {
	fmt.Print(`go-csv CSV 小工具

用法:
  go-csv stats <文件>                     看行数/列数/列类型
  go-csv sum <文件> -col <列>             数值列求和(列名或1起列号)
  go-csv mean <文件> -col <列>            数值列求均值
  go-csv max <文件> -col <列>             数值列最大值
  go-csv min <文件> -col <列>             数值列最小值
  go-csv filter <文件> -col <列> -val <值>  按列筛选
  go-csv sort <文件> -col <列> [-desc]    按列排序
`)
}

// readRows 读 CSV，返回全部记录（含表头）。错误由调用方处理。
func readRows(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // 容忍每行列数不一致
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("文件是空的")
	}
	return records, nil
}

// colIndex 把列名或列号(1起)解析成下标；找不到返回 -1。
func colIndex(header []string, col string) int {
	if n, err := strconv.Atoi(col); err == nil {
		if n >= 1 && n <= len(header) {
			return n - 1
		}
		return -1
	}
	for i, h := range header {
		if strings.EqualFold(strings.TrimSpace(h), strings.TrimSpace(col)) {
			return i
		}
	}
	return -1
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return err == nil
}

// numericCol 提取某列的可用数值，返回数值切片与列名。col 无效或无数值时返回错误。
func numericCol(records [][]string, col string) ([]float64, string, error) {
	header := records[0]
	body := records[1:]
	idx := colIndex(header, col)
	if idx < 0 {
		return nil, "", fmt.Errorf("找不到列: %s", col)
	}
	var vals []float64
	for _, row := range body {
		if idx >= len(row) {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(row[idx]), 64)
		if err == nil {
			vals = append(vals, v)
		}
	}
	if len(vals) == 0 {
		return nil, "", fmt.Errorf("列 %q 没有可用的数值", header[idx])
	}
	return vals, header[idx], nil
}

func cmdStats(records [][]string) {
	header := records[0]
	body := records[1:]
	fmt.Printf("行数(不含表头): %d\n", len(body))
	fmt.Printf("列数: %d\n", len(header))
	for i, h := range header {
		numeric := 0
		for _, row := range body {
			if i < len(row) && isNumber(row[i]) {
				numeric++
			}
		}
		kind := "文本"
		if len(body) > 0 && numeric == len(body) {
			kind = "数值"
		} else if numeric > 0 {
			kind = "混合"
		}
		fmt.Printf("  列%d %q: %s (%d/%d 行为数字)\n", i+1, h, kind, numeric, len(body))
	}
}

func cmdSum(records [][]string, col string) error {
	vals, name, err := numericCol(records, col)
	if err != nil {
		return err
	}
	total := 0.0
	for _, v := range vals {
		total += v
	}
	fmt.Printf("列 %q 求和: %.2f (共 %d 个数值)\n", name, total, len(vals))
	return nil
}

func cmdMean(records [][]string, col string) error {
	vals, name, err := numericCol(records, col)
	if err != nil {
		return err
	}
	total := 0.0
	for _, v := range vals {
		total += v
	}
	fmt.Printf("列 %q 均值: %.4f (共 %d 个数值)\n", name, total/float64(len(vals)), len(vals))
	return nil
}

func cmdMax(records [][]string, col string) error {
	vals, name, err := numericCol(records, col)
	if err != nil {
		return err
	}
	m := vals[0]
	for _, v := range vals[1:] {
		if v > m {
			m = v
		}
	}
	fmt.Printf("列 %q 最大值: %v (共 %d 个数值)\n", name, m, len(vals))
	return nil
}

func cmdMin(records [][]string, col string) error {
	vals, name, err := numericCol(records, col)
	if err != nil {
		return err
	}
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	fmt.Printf("列 %q 最小值: %v (共 %d 个数值)\n", name, m, len(vals))
	return nil
}

func cmdFilter(records [][]string, col, val string) error {
	header := records[0]
	body := records[1:]
	idx := colIndex(header, col)
	if idx < 0 {
		return fmt.Errorf("找不到列: %s", col)
	}
	fmt.Println(strings.Join(header, ","))
	hits := 0
	for _, row := range body {
		if idx < len(row) && strings.EqualFold(strings.TrimSpace(row[idx]), strings.TrimSpace(val)) {
			fmt.Println(strings.Join(row, ","))
			hits++
		}
	}
	fmt.Printf("命中 %d 行\n", hits)
	return nil
}

func cmdSort(records [][]string, col string, desc bool) error {
	header := records[0]
	body := records[1:]
	idx := colIndex(header, col)
	if idx < 0 {
		return fmt.Errorf("找不到列: %s", col)
	}
	// 按该列是否整体为数值决定排序方式
	numeric := len(body) > 0
	var nums []float64
	for _, row := range body {
		if idx >= len(row) || !isNumber(row[idx]) {
			numeric = false
			break
		}
	}
	if numeric {
		nums = make([]float64, len(body))
		for i, row := range body {
			nums[i], _ = strconv.ParseFloat(strings.TrimSpace(row[idx]), 64)
		}
		order := make([]int, len(body))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool {
			if desc {
				return nums[order[a]] > nums[order[b]]
			}
			return nums[order[a]] < nums[order[b]]
		})
		fmt.Println(strings.Join(header, ","))
		for _, i := range order {
			fmt.Println(strings.Join(body[i], ","))
		}
		return nil
	}
	order := make([]int, len(body))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		va := ""
		vb := ""
		if idx < len(body[a]) {
			va = strings.TrimSpace(body[a][idx])
		}
		if idx < len(body[b]) {
			vb = strings.TrimSpace(body[b][idx])
		}
		if desc {
			return va > vb
		}
		return va < vb
	})
	fmt.Println(strings.Join(header, ","))
	for _, i := range order {
		fmt.Println(strings.Join(body[i], ","))
	}
	return nil
}

func main() {
	if len(os.Args) < 3 {
		usage()
		return
	}
	cmd := os.Args[1]
	path := os.Args[2]
	// 简单解析 -col / -val / -desc
	var col, val string
	desc := false
	for i := 3; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "-col":
			if i+1 < len(os.Args) {
				col = os.Args[i+1]
				i++
			}
		case "-val":
			if i+1 < len(os.Args) {
				val = os.Args[i+1]
				i++
			}
		case "-desc":
			desc = true
		}
	}
	records, err := readRows(path)
	if err != nil {
		fmt.Println("读取失败:", err)
		os.Exit(1)
	}
	var e error
	switch cmd {
	case "stats":
		cmdStats(records)
	case "sum":
		if col == "" {
			fmt.Println("需要 -col")
			return
		}
		e = cmdSum(records, col)
	case "mean":
		if col == "" {
			fmt.Println("需要 -col")
			return
		}
		e = cmdMean(records, col)
	case "max":
		if col == "" {
			fmt.Println("需要 -col")
			return
		}
		e = cmdMax(records, col)
	case "min":
		if col == "" {
			fmt.Println("需要 -col")
			return
		}
		e = cmdMin(records, col)
	case "filter":
		if col == "" || val == "" {
			fmt.Println("需要 -col 和 -val")
			return
		}
		e = cmdFilter(records, col, val)
	case "sort":
		if col == "" {
			fmt.Println("需要 -col")
			return
		}
		e = cmdSort(records, col, desc)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Println("未知命令:", cmd)
		usage()
	}
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}
}
