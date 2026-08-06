// go-csv 是一个纯标准库实现的 CSV 小工具。
// 子命令：
//   stats  统计行数、列数、各列是否全为数字
//   sum    对某数值列求和  -col 列名或列号(从1起)
//   mean   对某数值列求均值
//   filter 按某列等于某值筛选行  -col -val
// 依赖只有 encoding/csv、strconv、strings、fmt、os、sort。
package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func usage() {
	fmt.Print(`go-csv CSV 小工具

用法:
  go-csv stats <文件>                看行数/列数/列类型
  go-csv sum <文件> -col <列>        数值列求和(列名或1起列号)
  go-csv mean <文件> -col <列>       数值列求均值
  go-csv filter <文件> -col <列> -val <值>   按列筛选
`)
}

// readRows 读 CSV，返回表头和其余行。
func readRows(path string) ([]string, [][]string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println("打开失败:", err)
		os.Exit(1)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // 容忍每行列数不一致
	records, err := r.ReadAll()
	if err != nil {
		fmt.Println("解析失败:", err)
		os.Exit(1)
	}
	if len(records) == 0 {
		fmt.Println("文件是空的")
		os.Exit(1)
	}
	header := records[0]
	body := records[1:]
	return header, body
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

func cmdStats(path string) {
	header, body := readRows(path)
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

func numericCol(path, col string) ([]float64, string) {
	header, body := readRows(path)
	idx := colIndex(header, col)
	if idx < 0 {
		fmt.Println("找不到列:", col)
		os.Exit(1)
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
		fmt.Println("该列没有可用的数值")
		os.Exit(1)
	}
	return vals, header[idx]
}

func cmdSum(path, col string) {
	vals, name := numericCol(path, col)
	total := 0.0
	for _, v := range vals {
		total += v
	}
	fmt.Printf("列 %q 求和: %.2f (共 %d 个数值)\n", name, total, len(vals))
}

func cmdMean(path, col string) {
	vals, name := numericCol(path, col)
	total := 0.0
	for _, v := range vals {
		total += v
	}
	fmt.Printf("列 %q 均值: %.4f (共 %d 个数值)\n", name, total/float64(len(vals)), len(vals))
}

func cmdFilter(path, col, val string) {
	header, body := readRows(path)
	idx := colIndex(header, col)
	if idx < 0 {
		fmt.Println("找不到列:", col)
		os.Exit(1)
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
}

func main() {
	if len(os.Args) < 3 {
		usage()
		return
	}
	cmd := os.Args[1]
	path := os.Args[2]
	// 简单解析 -col / -val
	var col, val string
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
		}
	}
	switch cmd {
	case "stats":
		cmdStats(path)
	case "sum":
		if col == "" {
			fmt.Println("需要 -col")
			return
		}
		cmdSum(path, col)
	case "mean":
		if col == "" {
			fmt.Println("需要 -col")
			return
		}
		cmdMean(path, col)
	case "filter":
		if col == "" || val == "" {
			fmt.Println("需要 -col 和 -val")
			return
		}
		cmdFilter(path, col, val)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Println("未知命令:", cmd)
		usage()
	}
}
